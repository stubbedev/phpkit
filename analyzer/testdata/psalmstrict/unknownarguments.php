<?php

declare(strict_types=1);

namespace Fixtures\UnknownArguments;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Table
{
    /** @param array<TKey, TValue> $rows */
    public function __construct(private array $rows)
    {
    }

    /** @return self<TValue, TKey> */
    public function flipped(): self
    {
        return new self(array_flip($this->rows));
    }

    /** @param callable(TValue, TKey): void $do */
    public function each(callable $do): void
    {
        foreach ($this->rows as $key => $value) {
            $do($value, $key);
        }
    }

    /** @return TKey */
    public function firstKey(): mixed
    {
        return key($this->rows);
    }

    /** @return TValue */
    public function first(): mixed
    {
        return current($this->rows);
    }
}

final class Reader
{
    /** @param array<string, string> $names */
    public function eachKey(array $rows, array $names): void
    {
        (new Table($rows))->flipped()->each(static function ($value, $key) use ($names): void {
            echo $names[$key] ?? '';
        });
    }

    /** @param array<string, string> $names */
    public function keyOf(array $rows, array $names): string
    {
        return $names[(new Table($rows))->flipped()->firstKey()] ?? '';
    }

    /**
     * @param Table<mixed, int> $table
     * @param array<string, string> $names
     */
    public function declaredKey(Table $table, array $names): string
    {
        return $names[$table->firstKey()] ?? '';
    }

    /** @param array<string, string> $names */
    public function valueOf(array $rows, array $names): string
    {
        return $names[(new Table($rows))->first()] ?? '';
    }

    public function length(array $rows): int
    {
        return strlen((new Table($rows))->flipped()->firstKey());
    }
}
