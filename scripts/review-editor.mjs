// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { createServer } from 'node:http';
import { createHash, generateKeyPairSync, randomBytes, sign } from 'node:crypto';

const issuer = 'http://127.0.0.1:5199';
const audience = 'qqg-local-review';
const secret = process.env.QQG_OIDC_CLIENT_SECRET;
const origin = new URL(process.env.QQG_WEB_ORIGIN ?? 'http://localhost:5173');
if (!secret || secret.length < 32 || origin.protocol !== 'http:' ||
    !['localhost', '127.0.0.1'].includes(origin.hostname) || origin.href !== origin.origin + '/') {
  throw new Error('Configure a local web origin and a random fixture client secret (32 characters minimum).');
}
const callback = origin.origin + '/auth/callback';
const codes = new Map();
const { publicKey, privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
const encode = (value) => Buffer.from(JSON.stringify(value)).toString('base64url');
const fingerprint = (value) => createHash('sha256').update(value).digest('base64url');
const authentication = 'Basic ' + Buffer.from(audience + ':' + secret).toString('base64');

createServer(async (request, response) => {
  const url = new URL(request.url, issuer);
  const json = (status, value) => {
    response.writeHead(status, { 'content-type': 'application/json', 'cache-control': 'no-store' });
    response.end(JSON.stringify(value));
  };

  if (url.pathname === '/.well-known/openid-configuration') {
    return json(200, {
      issuer, authorization_endpoint: issuer + '/authorize', token_endpoint: issuer + '/token',
      jwks_uri: issuer + '/keys', id_token_signing_alg_values_supported: ['RS256'],
      code_challenge_methods_supported: ['S256']
    });
  }

  if (url.pathname === '/keys') {
    return json(200, { keys: [{ ...publicKey.export({ format: 'jwk' }), kid: 'review', use: 'sig', alg: 'RS256' }] });
  }

  if (url.pathname === '/authorize') {
    const { searchParams: query } = url;
    if (query.get('redirect_uri') !== callback || query.get('client_id') !== audience ||
        query.get('code_challenge_method') !== 'S256' ||
        !query.get('code_challenge') || !query.get('nonce') || !query.get('state')) {
      return json(400, { error: 'invalid_request' });
    }
    const now = Date.now();
    for (const [code, attempt] of codes) if (attempt.expires < now) codes.delete(code);
    if (codes.size >= 64) return json(429, { error: 'temporarily_unavailable' });
    const code = randomBytes(32).toString('base64url');
    codes.set(code, { nonce: query.get('nonce'), challenge: query.get('code_challenge'), expires: now + 120_000 });
    const location = new URL(callback);
    location.searchParams.set('code', code);
    location.searchParams.set('state', query.get('state'));
    response.writeHead(302, { location: location.href, 'cache-control': 'no-store' });
    return response.end();
  }

  if (url.pathname === '/token' && request.method === 'POST') {
    if (request.headers.authorization !== authentication) return json(401, { error: 'invalid_client' });
    let body = '';
    for await (const chunk of request) {
      body += chunk;
      if (body.length > 4_096) return json(400, { error: 'invalid_request' });
    }
    const form = new URLSearchParams(body);
    const code = form.get('code');
    const attempt = codes.get(code);
    codes.delete(code);
    if (!attempt || attempt.expires < Date.now() || form.get('redirect_uri') !== callback ||
        fingerprint(form.get('code_verifier') ?? '') !== attempt.challenge) {
      return json(400, { error: 'invalid_grant' });
    }
    const now = Math.floor(Date.now() / 1_000);
    const claims = {
      iss: issuer, aud: audience, sub: 'local-review-editor', nonce: attempt.nonce, iat: now, exp: now + 60,
      amr: process.env.QQG_REVIEW_WITHOUT_MFA === '1' ? [] : ['mfa']
    };
    const token = encode({ alg: 'RS256', kid: 'review' }) + '.' + encode(claims);
    return json(200, {
      access_token: randomBytes(24).toString('base64url'), token_type: 'Bearer', expires_in: 60,
      id_token: token + '.' + sign('RSA-SHA256', Buffer.from(token), privateKey).toString('base64url')
    });
  }

  return json(404, { error: 'not_found' });
}).listen(5199, '127.0.0.1', () => console.log('Local review identity provider is ready at ' + issuer));
