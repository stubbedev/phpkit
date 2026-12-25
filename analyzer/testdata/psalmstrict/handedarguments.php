<?php

namespace App\HandedArguments;

/**
 * @template TValue
 * @template TArgs
 * @param TValue|\Closure(TArgs): TValue $value
 * @param TArgs ...$args
 * @return TValue
 */
function value($value, ...$args)
{
    if ($value instanceof \Closure) {
        return $value(...$args);
    }

    return $value;
}

/**
 * @template TValue
 * @template TArgs
 * @param TValue|\Closure(TArgs): TValue $value
 * @return TValue|null
 */
function when(mixed $condition, $value)
{
    if ($condition !== null) {
        return value($value, $condition);
    }

    return null;
}

/**
 * @template TArgs
 * @param \Closure(TArgs): int $count
 */
function counted(\Closure $count, mixed $given): int
{
    return $count($given) + value($count, $given);
}

/**
 * @template TArgs
 * @param \Closure(TArgs): int $count
 * @param TArgs $given
 */
function tied(\Closure $count, $given): int
{
    return $count($given) + value($count, $given);
}

/** @param \Closure(mixed): int $count */
function anything(\Closure $count, mixed $given): int
{
    return $count($given) + value($count, $given);
}

function identity(mixed $given): mixed
{
    return value(
        /**
         * @template T
         * @param T $taken
         * @return T
         */
        static fn ($taken) => $taken,
        $given,
    );
}
