-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE publication_form_options (
    kind text NOT NULL CHECK (kind IN ('language', 'topic', 'platform')),
    label text NOT NULL CHECK (char_length(label) BETWEEN 1 AND 60),
    PRIMARY KEY (kind, label)
);

INSERT INTO publication_form_options (kind, label) VALUES
    ('language', 'Английский'), ('language', 'Арабский'), ('language', 'Белорусский'),
    ('language', 'Испанский'), ('language', 'Казахский'), ('language', 'Китайский'),
    ('language', 'Кыргызский'), ('language', 'Немецкий'), ('language', 'Польский'),
    ('language', 'Португальский'), ('language', 'Русский'), ('language', 'Таджикский'),
    ('language', 'Турецкий'), ('language', 'Туркменский'), ('language', 'Узбекский'),
    ('language', 'Украинский'), ('language', 'Филиппинский'), ('language', 'Французский'),
    ('language', 'Японский'), ('language', 'Другой язык'),
    ('topic', 'Активизм'), ('topic', 'Игры'), ('topic', 'Квир-культура'),
    ('topic', 'Кино'), ('topic', 'Литература'), ('topic', 'Музыка'), ('topic', 'Наука'),
    ('topic', 'Образование'), ('topic', 'Повседневность'), ('topic', 'Путешествия'),
    ('topic', 'Технологии'), ('topic', 'Юмор'), ('topic', 'Другая тема'),
    ('platform', 'Bluesky'), ('platform', 'Facebook'), ('platform', 'Instagram'),
    ('platform', 'Mastodon'), ('platform', 'Telegram'), ('platform', 'Threads'),
    ('platform', 'TikTok'), ('platform', 'Twitch'), ('platform', 'VK'),
    ('platform', 'YouTube'), ('platform', 'Свой сайт'), ('platform', 'Другая площадка');
