CREATE TABLE IF NOT EXISTS lecturemate_oge6 (
    id text PRIMARY KEY,
    equation text NOT NULL,
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    topic text NOT NULL CHECK (topic IN ('common', 'decimal', 'mixed'))
);

INSERT INTO lecturemate_oge6 (id, equation, difficulty, topic) VALUES
    ('oge6_01', '3/8 + 5/16',                       'easy',   'common'),
    ('oge6_02', '7/10 − 3/8',                       'easy',   'common'),
    ('oge6_03', '5/12 × 9/10',                      'easy',   'common'),
    ('oge6_04', '(7/20) ÷ (7/8)',                   'medium', 'common'),
    ('oge6_05', '1/8 − 9/20 + 3/10',                'medium', 'common'),
    ('oge6_06', '(11/12 − 5/12) × (−7/10)',         'medium', 'common'),
    ('oge6_07', '(5/16 + 7/8) ÷ (19/10)',           'hard',   'common'),
    ('oge6_08', '(3/4 − 11/8) × (−2/5) + 7/20',     'hard',   'common'),
    ('oge6_09', '4,7 + 3,85',                        'easy',   'decimal'),
    ('oge6_10', '13,06 − 7,8',                       'easy',   'decimal'),
    ('oge6_11', '2,5 × 0,36',                        'easy',   'decimal'),
    ('oge6_12', '8,64 ÷ 1,2',                        'easy',   'decimal'),
    ('oge6_13', '0,51 − 3,7',                        'easy',   'decimal'),
    ('oge6_14', '6,4 − 2,5 × 1,6',                   'medium', 'decimal'),
    ('oge6_15', '(9,08 − 2,6) ÷ 0,8',                'medium', 'decimal'),
    ('oge6_16', '1,75 × (−0,48)',                    'medium', 'decimal'),
    ('oge6_17', '(−3,6 + 0,45) ÷ 0,75 + 1,2',        'hard',   'decimal'),
    ('oge6_18', '0,125 × (8,4 − 2,8) − 0,36 ÷ 0,9',  'hard',   'decimal'),
    ('oge6_19', '0,45 + 7/20',                       'easy',   'mixed'),
    ('oge6_20', '9/8 − 1,6',                         'easy',   'mixed'),
    ('oge6_21', '(3/8) ÷ 0,6',                       'medium', 'mixed'),
    ('oge6_22', '1,75 × (2/5 − 0,8)',                'medium', 'mixed'),
    ('oge6_23', '(0,85 − 7/20) ÷ (5/8) + 0,06',      'hard',   'mixed')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS lecturemate_oge6_solves (
    account_id bigint NOT NULL REFERENCES lecturemate_accounts(id) ON DELETE CASCADE,
    task_id text NOT NULL REFERENCES lecturemate_oge6(id),
    points smallint NOT NULL CHECK (points BETWEEN 1 AND 3),
    solved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, task_id)
);
CREATE INDEX IF NOT EXISTS lecturemate_oge6_solves_recent
    ON lecturemate_oge6_solves (account_id, solved_at DESC, task_id);

CREATE TABLE IF NOT EXISTS lecturemate_oge8 (
    id text PRIMARY KEY,
    equation text NOT NULL,
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard'))
);

INSERT INTO lecturemate_oge8 (id, equation, difficulty) VALUES
    ('oge8_01', $$\sqrt{81} + \sqrt{49}$$,                           'easy'),
    ('oge8_02', $$(-4)^{2} - 2^{3}$$,                                 'easy'),
    ('oge8_03', $$\sqrt{0{,}36} + 0{,}5^{2}$$,                       'easy'),
    ('oge8_04', $$5^{4} \div 5^{2}$$,                                'easy'),
    ('oge8_05', $$\sqrt{121} - \sqrt{64}$$,                          'easy'),
    ('oge8_06', $$2^{-3} + 2^{-2}$$,                                 'easy'),
    ('oge8_07', $$\sqrt{\frac{49}{100}}$$,                           'easy'),
    ('oge8_08', $$\sqrt{(-13)^{2}}$$,                                'easy'),
    ('oge8_09', $$\sqrt{7} \cdot \sqrt{28}$$,                        'medium'),
    ('oge8_10', $$\frac{\sqrt{75}}{\sqrt{3}}$$,                       'medium'),
    ('oge8_11', $$(3^{2})^{3} \div 3^{4}$$,                          'medium'),
    ('oge8_12', $$3^{-7} \cdot (3^{3})^{3}$$,                        'medium'),
    ('oge8_13', $$\sqrt{98} \cdot \sqrt{2} - 11$$,                   'medium'),
    ('oge8_14', $$(\sqrt{13} - 2)(\sqrt{13} + 2)$$,                  'medium'),
    ('oge8_15', $$\frac{(0{,}2)^{3}}{(0{,}2)^{2}}$$,                'medium'),
    ('oge8_16', $$(-2)^{5} - (-3)^{3}$$,                             'medium'),
    ('oge8_17', $$\sqrt{48} \div (2\sqrt{3})$$,                       'medium'),
    ('oge8_18', $$\sqrt{32} \cdot \sqrt{8} + 2^{-1}$$,               'medium'),
    ('oge8_19', $$\frac{18^{3}}{2^{2} \cdot 9^{2}}$$,                'hard'),
    ('oge8_20', $$(\sqrt{7} + 3)^{2} - 6\sqrt{7}$$,                 'hard'),
    ('oge8_21', $$\frac{\sqrt{45} - \sqrt{5}}{\sqrt{20}}$$,            'hard'),
    ('oge8_22', $$\frac{1}{\sqrt{5}-2} - \sqrt{5}$$,                  'hard'),
    ('oge8_23', $$(2\sqrt{3} - 1)(2\sqrt{3} + 1) - 5^{-1}$$,         'hard'),
    ('oge8_24', $$\frac{(\sqrt{6} - 2)^{2} + 4\sqrt{6}}{8}$$,         'hard'),
    ('oge8_25', $$\sqrt{(15-18)^{2}} + \frac{4^{3}}{2^{7}}$$,         'hard'),
    ('oge8_26', $$\frac{(\sqrt{5})^{4} - (\sqrt{5})^{2}}{16}$$,        'hard')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS lecturemate_oge8_solves (
    account_id bigint NOT NULL REFERENCES lecturemate_accounts(id) ON DELETE CASCADE,
    task_id text NOT NULL REFERENCES lecturemate_oge8(id),
    points smallint NOT NULL CHECK (points BETWEEN 1 AND 3),
    solved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, task_id)
);
CREATE INDEX IF NOT EXISTS lecturemate_oge8_solves_recent
    ON lecturemate_oge8_solves (account_id, solved_at DESC, task_id);

CREATE TABLE IF NOT EXISTS lecturemate_oge_practice (
    id text PRIMARY KEY,
    equation text NOT NULL,
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    kind text NOT NULL CHECK (kind IN ('oge7', 'oge9', 'oge10', 'oge11', 'oge12', 'oge13', 'oge14')),
    topic text NOT NULL,
    details jsonb NOT NULL,
    answer text NOT NULL
);
CREATE INDEX IF NOT EXISTS lecturemate_oge_practice_kind_topic ON lecturemate_oge_practice (kind, topic);
ALTER TABLE lecturemate_oge_practice DROP CONSTRAINT IF EXISTS lecturemate_oge_practice_kind_check;
ALTER TABLE lecturemate_oge_practice ADD CONSTRAINT lecturemate_oge_practice_kind_check CHECK (kind IN ('oge7', 'oge9', 'oge10', 'oge11', 'oge12', 'oge13', 'oge14'));
CREATE TABLE IF NOT EXISTS lecturemate_oge_practice_solves (
    account_id bigint NOT NULL REFERENCES lecturemate_accounts(id) ON DELETE CASCADE,
    task_id text NOT NULL REFERENCES lecturemate_oge_practice(id),
    points smallint NOT NULL CHECK (points BETWEEN 1 AND 3),
    solved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, task_id)
);
CREATE INDEX IF NOT EXISTS lecturemate_oge_practice_solves_recent
    ON lecturemate_oge_practice_solves (account_id, solved_at DESC, task_id);

CREATE OR REPLACE VIEW lecturemate_catalog AS
SELECT id, equation, difficulty, 'quadratic'::text AS kind, ''::text AS topic, NULL::jsonb AS details FROM quadratic_equations
UNION ALL
SELECT id, equation, difficulty, 'oge6'::text, topic, NULL::jsonb FROM lecturemate_oge6
UNION ALL
SELECT id, equation, difficulty, 'oge8'::text, 'powers-roots'::text, NULL::jsonb FROM lecturemate_oge8
UNION ALL
SELECT id, equation, difficulty, kind, topic, details FROM lecturemate_oge_practice;

CREATE OR REPLACE VIEW lecturemate_all_solves AS
SELECT account_id, task_id, points, solved_at FROM lecturemate_solves
UNION ALL
SELECT account_id, task_id, points, solved_at FROM lecturemate_oge6_solves
UNION ALL
SELECT account_id, task_id, points, solved_at FROM lecturemate_oge8_solves
UNION ALL
SELECT account_id, task_id, points, solved_at FROM lecturemate_oge_practice_solves;
