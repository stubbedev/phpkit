<?php

namespace App\TemplateKeyArguments;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Bag
{
    /**
     * @param array-key $key
     * @param array $plain
     * @param array<mixed> $mixedValues
     * @param list<mixed> $list
     * @param array<int, mixed> $ints
     * @param array<array-key, TValue> $anyKeys
     * @param iterable<mixed> $anything
     * @param iterable<int, mixed> $intKeys
     * @param iterable<array-key, TValue> $anyIterable
     * @param array<TKey, TValue> $own
     * @param list<TKey> $keys
     */
    public function run($key, array $plain, array $mixedValues, array $list, array $ints, array $anyKeys, iterable $anything, iterable $intKeys, iterable $anyIterable, array $own, array $keys): void
    {
        $this->take($key);
        $this->pairs($plain);
        $this->pairs($mixedValues);
        $this->pairs($list);
        $this->pairs($ints);
        $this->pairs($anyKeys);
        $this->pairs($anything);
        $this->pairs($intKeys);
        $this->pairs($anyIterable);
        $this->pairs($own);
        $this->pairs($keys);
        $this->entries($plain);
        $this->entries($anyKeys);
        $this->entries($ints);
        $this->ints([$key]);
        $this->text($key);
    }

    /** @param TKey $key */
    public function take($key): void
    {
    }

    /** @param iterable<TKey, mixed> $pairs */
    public function pairs(iterable $pairs): void
    {
    }

    /** @param array<TKey, mixed> $entries */
    public function entries(array $entries): void
    {
    }

    /** @param list<int> $values */
    public function ints(array $values): void
    {
    }

    public function text(string $text): void
    {
    }
}
