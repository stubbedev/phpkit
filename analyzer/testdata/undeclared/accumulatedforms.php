<?php

namespace AccumulatedForms;

/** @param list<int> $items */
function nested(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => [$carry, $item], null);

    return $all;
}

/** @param list<int> $items */
function summed(array $items)
{
    $sum = array_reduce($items, fn ($carry, $item) => $carry + $item, 0);

    return $sum;
}

/** @param list<int> $items */
function joined(array $items)
{
    $text = array_reduce($items, fn ($carry, $item) => $carry . $item, '');

    return $text;
}

/** @template T */
final class Holder
{
    /** @param T $held */
    public function __construct(public mixed $held)
    {
    }
}

/** @param list<int> $items */
function wrapped(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => [$carry], 'a');

    return $all;
}

/** @param list<int> $items */
function named(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => ['of' => $carry, 'at' => $item], []);

    return $all;
}

/** @param list<int> $items */
function appended(array $items)
{
    $all = array_reduce($items, function ($carry, $item) {
        $carry[] = $carry;

        return $carry;
    }, []);

    return $all;
}

/** @param list<int> $items */
function held(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => new Holder($carry), null);

    return $all;
}

/** @param list<int> $items */
function lengthened(array $items)
{
    $text = array_reduce($items, fn ($carry, $item) => $carry . 'x', 'a');

    return $text;
}

/** @param list<int> $items */
function called(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => fn () => $carry, null);

    return $all;
}

/** @param list<int> $items */
function turned(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => is_array($carry) ? $item : (is_int($carry) ? 'x' . $carry : [$carry]), 1);

    return $all;
}
