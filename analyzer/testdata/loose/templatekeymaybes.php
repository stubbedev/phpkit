<?php

namespace App\Loose;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class TemplateKeyMaybes
{
    /**
     * @param array-key $key
     * @param array<int, mixed> $ints
     * @param iterable<int, mixed> $intKeys
     */
    public function run($key, array $ints, iterable $intKeys): void
    {
        $this->take($key);
        $this->pairs($ints);
        $this->pairs($intKeys);
    }

    /** @param TKey $key */
    public function take($key): void
    {
    }

    /** @param iterable<TKey, mixed> $pairs */
    public function pairs(iterable $pairs): void
    {
    }
}
