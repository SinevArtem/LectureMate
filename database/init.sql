CREATE TABLE quadratic_equations (
    id text PRIMARY KEY,
    a smallint NOT NULL CHECK (a <> 0),
    b smallint NOT NULL,
    c smallint NOT NULL,
    equation text NOT NULL,
    x1 numeric(40, 20),
    x2 numeric(40, 20),
    discriminant integer NOT NULL CHECK (discriminant = b::integer * b - 4 * a::integer * c),
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    UNIQUE (a, b, c),
    CHECK ((discriminant < 0 AND x1 IS NULL AND x2 IS NULL) OR
           (discriminant >= 0 AND x1 IS NOT NULL AND x2 IS NOT NULL AND x1 <= x2)),
    CHECK (discriminant <> 0 OR x1 = x2)
);

WITH coefficients AS (
    SELECT a, b, c, b*b - 4*a*c AS d
    FROM generate_series(-10, 10) AS a
    CROSS JOIN generate_series(-10, 10) AS b
    CROSS JOIN generate_series(-10, 10) AS c
    WHERE a <> 0
), values_with_sqrt AS (
    SELECT *, CASE WHEN d >= 0 THEN sqrt(d::numeric(40, 24)) END AS square_root
    FROM coefficients
)
INSERT INTO quadratic_equations (id, a, b, c, equation, x1, x2, discriminant, difficulty)
SELECT 'q_' || a || '_' || b || '_' || c, a, b, c,
       CASE a WHEN 1 THEN '' WHEN -1 THEN '−' ELSE a::text END || 'x²' ||
       CASE WHEN b = 0 THEN '' ELSE
           CASE WHEN b < 0 THEN ' − ' ELSE ' + ' END ||
           CASE WHEN abs(b) = 1 THEN '' ELSE abs(b)::text END || 'x'
       END ||
       CASE WHEN c = 0 THEN '' ELSE
           CASE WHEN c < 0 THEN ' − ' ELSE ' + ' END || abs(c)::text
       END || ' = 0',
       (-b - sign(a::numeric) * square_root) / (2 * a),
       (-b + sign(a::numeric) * square_root) / (2 * a),
       d,
       CASE WHEN d < 0 OR square_root <> trunc(square_root) THEN 'hard'
            WHEN a = 1 THEN 'easy' ELSE 'medium' END
FROM values_with_sqrt;

CREATE INDEX quadratic_equations_difficulty_id ON quadratic_equations (difficulty, id);
