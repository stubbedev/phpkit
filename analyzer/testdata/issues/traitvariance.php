<?php

namespace App\TraitVariance;

/**
 * @template-covariant TValue
 */
trait Holds
{
    /** @param TValue $value */
    public function put($value): void
    {
    }
}

/**
 * @template-covariant TValue
 */
class First
{
    /** @use Holds<TValue> */
    use Holds;
}

/**
 * @template-covariant TValue
 */
class Second
{
    /** @use Holds<TValue> */
    use Holds;
}

/**
 * @template TValue
 */
class Invariant
{
    /** @use Holds<TValue> */
    use Holds;
}
