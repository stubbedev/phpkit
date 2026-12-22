<?php

/** @template TKey of array-key */
final class Counted
{
    /** @param array<TKey, int> $counts */
    public function __construct(private array $counts)
    {
    }

    /**
     * @param array<string, float> $floats
     * @return array<int, float|int>
     */
    public function mode(array $floats): array
    {
        return array_map(fn ($key) => is_string($key) ? $floats[$key] ?? $key : $key, array_keys($this->counts));
    }
}
