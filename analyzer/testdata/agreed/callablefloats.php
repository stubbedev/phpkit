<?php

namespace Agreed\Callablefloats;

/**
 * @template K of array-key
 * @template V
 */
interface Items
{
    /** @return V */
    public function first(): mixed;
}

/** @param callable(): Items<int, float> $callback */
function takesItems(callable $callback): void
{
}

/** @param callable(): float $callback */
function takesFloat(callable $callback): void
{
}

/**
 * @param \Closure(): Items<int, float> $floats
 * @param \Closure(): Items<int, int> $ints
 * @param \Closure(): int $int
 */
function returned(\Closure $floats, \Closure $ints, \Closure $int): void
{
    takesItems($floats);
    takesItems($ints);
    takesFloat($int);
}
