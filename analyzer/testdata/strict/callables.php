<?php

namespace App\Strict;

/**
 * @param list<mixed> $values
 * @return array<int, mixed>
 */
function strings(array $values): array
{
    return array_filter($values, 'is_string');
}

final class Filters
{
    /**
     * @template TKey of array-key
     * @template TValue
     * @param array<TKey, TValue> $array
     * @param callable(TValue, TKey): bool $callback
     * @return array<TKey, TValue>
     */
    public static function where(array $array, callable $callback): array
    {
        return array_filter($array, $callback, ARRAY_FILTER_USE_BOTH);
    }

    /**
     * @template TKey of array-key
     * @template TValue
     * @param array<TKey, TValue> $array
     * @param callable(TValue, TKey): bool $callback
     * @return array<TKey, TValue>
     */
    public static function reject(array $array, callable $callback): array
    {
        return self::where($array, fn ($value, $key): bool => !$callback($value, $key));
    }
}

/**
 * @template TValue
 */
final class Comparing
{
    /** @param TValue $value */
    public function take($value): void
    {
    }

    /** @return callable(TValue, TValue): bool */
    public function comparator(): callable
    {
        return fn ($left, $right): bool => $left === $right;
    }

    public function run(mixed $value): bool
    {
        $this->take($value);
        $compare = $this->comparator();
        return $compare($value, $value);
    }
}

final class Exporter
{
    public static function export(mixed $value): string
    {
        return is_scalar($value) ? (string) $value : '';
    }

    /** @return array<mixed> */
    private function compiled(): array
    {
        return [];
    }

    public function lines(): string
    {
        [$routes] = $this->compiled();
        $code = '';
        foreach ($routes as $route) {
            $code .= vsprintf('%s', array_map([self::class, 'export'], $route));
        }
        return $code;
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 * @param array<TKey, TValue> $assoc
 * @return array<array-key, mixed>
 */
function copied(array $assoc): array
{
    $result = [];
    foreach ($assoc as $key => $value) {
        $result[$key] = $value;
    }
    return $result;
}

/**
 * @param list<string> $names
 */
function width(array $names): int
{
    return count($names);
}

/**
 * @param array<string, array{commands: list<string>}> $namespaces
 */
function namespaceWidth(array $namespaces): int
{
    return width(array_merge(...array_values(array_map(static fn ($namespace) => $namespace['commands'], $namespaces))));
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Sorted
{
    /** @param array<TKey, TValue> $items */
    public function __construct(private array $items)
    {
    }

    /** @param iterable<TKey, TValue> $items */
    public function make(iterable $items): int
    {
        return count($this->items);
    }

    /** @param callable(TValue, TKey): mixed $callback */
    public function sortBy(callable $callback): int
    {
        $results = [];
        foreach ($this->items as $key => $value) {
            $results[$key] = $callback($value, $key);
        }
        asort($results);
        foreach (array_keys($results) as $key) {
            $results[$key] = $this->items[$key];
        }
        return $this->make($results);
    }
}

final class Grouping
{
    /**
     * @param list<int|string> $keys
     * @param mixed $extra
     * @return array<self>
     */
    public function groups(array $keys, mixed $extra): array
    {
        $results = [];
        foreach ($keys as $key) {
            $results[$extra] = $this;
            if (!array_key_exists($key, $results)) {
                $results[$key] = $this;
            }
        }
        return $results;
    }
}

/** @template TValue */
final class Lookup
{
    /** @param (callable(TValue): bool)|TValue|string $key */
    public function first(mixed $key): void
    {
    }
}

/** @param Lookup<mixed> $lookup */
function lookedUp(Lookup $lookup): void
{
    $lookup->first(static fn ($value): bool => strlen($value) > 0);
}
