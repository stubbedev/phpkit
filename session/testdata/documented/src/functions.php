<?php

namespace App;

/**
 * Adds two numbers.
 *
 * Neither is changed, and
 *   what is indented stays so.
 *
 * @param int $a The first, which
 *               goes on.
 * @param int $b The second.
 * @return int The sum.
 * @deprecated Use + instead.
 * @see \App\Shape
 */
function add(int $a, int $b): int { return $a + $b; }

/** How wide a line is. */
const WIDTH = 80;

function silent(): void {}
