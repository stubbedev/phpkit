<?php

namespace App\Conditional;

function correlated(bool $verbose, array $rows): int
{
    if ($verbose) {
        $started = microtime(true);
    }
    $count = count($rows);
    if ($verbose) {
        echo $started;
    }
    if (!$verbose) {
        return $count;
    }
    return (int) $started;
}

function negated(?string $name): string
{
    $missing = $name === null;
    if (!$missing) {
        $label = 'x';
    } else {
        $fallback = 'y';
    }
    if ($missing) {
        return $fallback;
    }
    return $label;
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Keyed
{
    /** @param array<TKey, TValue> $items */
    public function __construct(private array $items)
    {
    }

    /** @return array<TKey, TValue> */
    public function all(): array
    {
        return $this->items;
    }

    /**
     * @template TNewKey of array-key|\UnitEnum
     * @param (callable(TValue, TKey): TNewKey)|array<mixed>|string $keyBy
     * @return self<($keyBy is (array<mixed>|string) ? array-key : (TNewKey is \UnitEnum ? array-key : TNewKey)), TValue>
     */
    public function keyBy($keyBy): self
    {
        return new self([]);
    }
}

/**
 * @param Keyed<int, string> $keyed
 * @param callable|array<mixed>|string $keyBy
 * @return array<array-key, string>
 */
function keyedBy(Keyed $keyed, $keyBy): array
{
    return $keyed->keyBy($keyBy)->all();
}
