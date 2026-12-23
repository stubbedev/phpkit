<?php

/**
 * @template TValue
 * @template TReason
 */
interface Promised
{
}

/**
 * @template TKey of array-key
 * @template TValue
 * @template TReason
 */
final class Settling
{
    /**
     * @param iterable<TKey, TValue|Promised<TValue, TReason>> $promises
     * @param callable(TValue, TKey): mixed $fulfilled
     */
    public function __construct(public iterable $promises, public mixed $fulfilled)
    {
    }
}

/**
 * @param array<int, Promised|null> $promises
 * @return array<int, mixed>
 */
function settle(array $promises): array
{
    $results = [];
    new Settling($promises, function ($result, $key) use (&$results): void {
        $results[$key] = $result;
    });

    return $results;
}
