<?php

namespace Inspect\WidenedFloats;

/** @param non-negative-float $left */
function lessened(float $left, int $steps): float
{
    while ($steps-- > 0) {
        $left -= 1.5;
    }

    return $left;
}

/** @param non-positive-float|null $left */
function raised(?float $left, int $steps): ?float
{
    while ($steps-- > 0) {
        if ($left !== null) {
            $left += 1.5;
        }
    }

    return $left;
}

/** @param positive-float $left */
function grown(float $left, int $steps): float
{
    while ($steps-- > 0) {
        $left += 1.5;
    }

    return $left;
}

/** @return list<float|null> */
function tenSteps(): array
{
    return [lessened(0.0, 10), raised(0.0, 10), grown(0.5, 10), lessened(INF, 10), grown(INF, 10)];
}
