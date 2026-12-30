<?php

namespace App;

/**
 * Something with a size.
 *
 * @property-read int $corners How many corners it has.
 * @method string label(int $n) Names it.
 */
interface Shape
{
    /**
     * Gives the area.
     *
     * In square metres.
     *
     * @param float $scale What to multiply with.
     * @param bool $round Whether to round.
     * @return float The area.
     * @throws \LogicException If it has none.
     * @internal
     */
    public function area(float $scale, bool $round): float;

    /** What all shapes are made of. */
    const MATTER = 'x';
}
