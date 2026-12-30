ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_description_length;

-- Reverse the short-description padding from the up migration.
-- Only strip the suffix when the leftover text is still shorter than 20 characters,
-- so later admin edits that happen to end with the same suffix stay intact.
UPDATE products
SET description = left(
        description,
        char_length(description) - char_length(' This pair is listed in the SneakVault catalog so members can compare fit and everyday wear.')
    ),
    updated_at = NOW()
WHERE right(
        description,
        char_length(' This pair is listed in the SneakVault catalog so members can compare fit and everyday wear.')
    ) = ' This pair is listed in the SneakVault catalog so members can compare fit and everyday wear.'
  AND char_length(btrim(left(
        description,
        char_length(description) - char_length(' This pair is listed in the SneakVault catalog so members can compare fit and everyday wear.')
    ))) < 20;

UPDATE products
SET description = v.previous_description,
    updated_at = NOW()
FROM (
    VALUES
        ('vault-runner-pro', 'Lightweight daily trainer with responsive cushioning.', 'Vault Runner Pro is a lightweight daily trainer with responsive cushioning for easy miles and weekday sessions. The breathable upper stays comfortable while the midsole keeps landings soft on pavement.'),
        ('court-classic-low', 'Clean low-top silhouette for everyday wear.', 'Court Classic Low keeps a clean low-top silhouette for everyday wear. The padded collar and durable outsole make it easy to move from the street to a casual court session.'),
        ('hoop-apex', 'Supportive basketball shoe built for quick cuts.', 'Hoop Apex is a supportive basketball shoe built for quick cuts and hard stops. Ankle lockdown and a grippy outsole help you stay planted when the pace of the game changes.'),
        ('ridge-tempo', 'Cushioned road runner for long weekday miles.', 'Ridge Tempo is a cushioned road runner for long weekday miles. The stable ride and breathable mesh keep daily training comfortable without feeling bulky.'),
        ('harbor-mile', 'Breathable mesh runner built for easy daily runs.', 'Harbor Mile is a breathable mesh runner built for easy daily runs. Soft cushioning and a flexible forefoot make recovery days and short commutes feel lighter.'),
        ('ember-stride', 'Responsive trainer with a stable heel for tempo sessions.', 'Ember Stride is a responsive trainer with a stable heel for tempo sessions. The locked-in midfoot helps you hold a faster pace without losing everyday comfort.'),
        ('summit-trail', 'Grippy trail shoe for packed dirt and wet paths.', 'Summit Trail is a grippy trail shoe for packed dirt and wet paths. A protective upper and aggressive outsole keep footing reliable when the route leaves the pavement.'),
        ('night-pace', 'Reflective road shoe for low-light evening runs.', 'Night Pace is a reflective road shoe for low-light evening runs. Cushioned landings and visible details help you keep a steady rhythm after dark.'),
        ('canvas-drift', 'Soft canvas sneaker with a clean everyday shape.', 'Canvas Drift is a soft canvas sneaker with a clean everyday shape. The flexible sole and simple upper work for campus walks, travel days, and relaxed weekends.'),
        ('metro-low', 'Low-profile leather sneaker for city commuting.', 'Metro Low is a low-profile leather sneaker for city commuting. The slim shape stays polished while the cushioned footbed handles long days on hard streets.'),
        ('atlas-court', 'Classic court sneaker with a padded collar.', 'Atlas Court is a classic court sneaker with a padded collar. The durable leather upper and cupsole give everyday outfits a familiar athletic base.'),
        ('pulse-street', 'Chunky street sneaker with a durable rubber cupsole.', 'Pulse Street is a chunky street sneaker with a durable rubber cupsole. Extra underfoot volume and a bold shape suit casual wear and all-day city walking.'),
        ('linen-walk', 'Light woven sneaker for warm-weather walks.', 'Linen Walk is a light woven sneaker for warm-weather walks. The airy upper and flexible sole keep warm days comfortable without looking like a training shoe.'),
        ('cedar-slip', 'Slip-on casual shoe with a flexible sole.', 'Cedar Slip is a slip-on casual shoe with a flexible sole. The easy entry and soft upper make short errands and travel days simple.'),
        ('oak-canvas', 'Relaxed canvas casual for weekend errands.', 'Oak Canvas is a relaxed canvas casual for weekend errands. A roomy fit and easy-wearing upper keep the shoe comfortable from morning coffee to late walks.'),
        ('dune-loafer', 'Easy loafer with a soft footbed and stitched upper.', 'Dune Loafer is an easy loafer with a soft footbed and stitched upper. The slip-on shape works for casual offices, dinners, and unhurried weekends.'),
        ('field-walker', 'Supportive walker for long days on your feet.', 'Field Walker is a supportive walker for long days on your feet. Stable cushioning and a secure heel help when errands and travel stretch across the whole day.'),
        ('rim-guard', 'High-cut basketball shoe with ankle support.', 'Rim Guard is a high-cut basketball shoe with ankle support. The structured collar and traction pattern are built for rebounding, cuts, and contact near the rim.'),
        ('baseline-high', 'Court shoe tuned for lateral cuts and stops.', 'Baseline High is a court shoe tuned for lateral cuts and stops. Sidewall support and a grippy outsole help you change direction without sliding.'),
        ('pivot-lock', 'Mid-cut basketball shoe with a locked-in fit.', 'Pivot Lock is a mid-cut basketball shoe with a locked-in fit. The secure midfoot wrap supports pivots and quick first steps on the court.'),
        ('fastbreak-mid', 'Lightweight mid-top for fast transitions.', 'Fastbreak Mid is a lightweight mid-top for fast transitions. Lower weight and a flexible ride suit players who push the ball up the floor.'),
        ('iron-tempo', 'Stable training shoe for lifting and sled work.', 'Iron Tempo is a stable training shoe for lifting and sled work. A firm base and secure upper keep your stance steady during heavy gym sessions.'),
        ('forge-cross', 'Cross-trainer with a wide base for mixed sessions.', 'Forge Cross is a cross-trainer with a wide base for mixed sessions. It balances stability for lifting with enough flex for short conditioning work.'),
        ('core-lift', 'Firm gym shoe for squats, jumps, and circuits.', 'Core Lift is a firm gym shoe for squats, jumps, and circuits. The flat, stable platform supports strength work without the soft ride of a road runner.')
) AS v(slug, previous_description, description)
WHERE products.slug = v.slug
  AND products.description = v.description;
