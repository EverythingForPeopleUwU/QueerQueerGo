# Automatic production updates

The release workflow publishes the `production` tag after a verified merge by Arina into `main` and successful checks. The VPS checks the tag every two minutes, pins the exact digest, backs up PostgreSQL and the current environment, and runs Compose. The updater uses the root Docker credentials already used for `sudo docker pull`.

Run the one-time setup from the checkout at `~/qqg-production-src` after the pull request merges.

```sh
cd ~/qqg-production-src
git fetch origin main
git switch main
git merge --ff-only origin/main
sudo install -m 0755 deploy/production/update.sh /usr/local/sbin/qqg-production-update
sudo install -m 0644 deploy/production/qqg-autodeploy.{service,timer} /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now qqg-autodeploy.timer
sudo systemctl start qqg-autodeploy.service
sudo journalctl -u qqg-autodeploy.service -n 25 --no-pager
```

A failed update restores the previous application containers using the previous environment. Database migrations are preserved. The journal identifies the backup directory for manual recovery. A failed digest is held in `~/qqg-production/.autodeploy-failed-image` until a new digest is published. To retry the same digest after fixing the problem, remove that marker and start the service. Keep backups according to the production retention policy and monitor their disk usage.
