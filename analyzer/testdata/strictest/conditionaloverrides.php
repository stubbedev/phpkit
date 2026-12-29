<?php

declare(strict_types=1);

namespace Strictest\ConditionalOverrides;

interface Reader
{
    /**
     * @template T of object
     * @param class-string<T>|string $type
     * @return ($type is class-string<T> ? T : mixed)
     */
    public function read(string $type): mixed;

    /** @return ($n is int ? string : int) */
    public function text(int|string $n): mixed;

    /** @return ($n is int ? string : int)|null */
    public function maybe(int|string $n): mixed;
}

class Files implements Reader
{
    public function read(string $type): \SplFileInfo
    {
        return new \SplFileInfo('');
    }

    public function text(int|string $n): string
    {
        return '';
    }

    public function maybe(int|string $n): ?int
    {
        return null;
    }
}

interface Lenient
{
    /** @return ($n is int ? string : int|string) */
    public function text(int|string $n): mixed;

    /** @return ($n is int ? string : int)|null */
    public function maybe(int|string $n): mixed;

    /** @return ($n is int ? \Absent\Node : int) */
    public function absent(int|string $n): mixed;

    /** @return ($type is class-string<object> ? object : mixed) */
    public function made(string $type): mixed;
}

final class Kept implements Lenient
{
    public function text(int|string $n): string
    {
        return (string) $n;
    }

    public function maybe(int|string $n): null
    {
        return null;
    }

    public function absent(int|string $n): int
    {
        return 1;
    }

    public function made(string $type): mixed
    {
        return class_exists($type) ? new $type() : null;
    }
}

interface Asked
{
    /** @return ($deep is true ? array<string, int> : string) */
    public function other(bool $deep): array|string;

    /** @return ($deep is true ? array<string, int> : string) */
    public function swapped(bool $deep): array|string;

    /** @return ($deep is true ? array<string, int> : string) */
    public function wider(bool $deep): array|string;

    /** @return ($deep is true ? array<string, int> : string) */
    public function negated(bool $deep): array|string;
}

final class Answered implements Asked
{
    /** @return ($deep is true ? array<string, string> : string) */
    public function other(bool $deep): array|string
    {
        return $deep ? ['a' => 'b'] : 'a';
    }

    /** @return ($deep is true ? string : array<string, int>) */
    public function swapped(bool $deep): array|string
    {
        return $deep ? 'a' : ['a' => 1];
    }

    /** @return ($deep is true ? array<string, int|string> : string) */
    public function wider(bool $deep): array|string
    {
        return $deep ? ['a' => 'b'] : 'a';
    }

    /** @return ($deep is not true ? array<string, int> : string) */
    public function negated(bool $deep): array|string
    {
        return $deep ? 'a' : ['a' => 1];
    }
}

final class Agreeing implements Asked
{
    /** @return ($deep is true ? array<string, int> : string) */
    public function other(bool $deep): array|string
    {
        return $deep ? ['a' => 1] : 'a';
    }

    /** @return ($deep is true ? array{a: int} : 'a') */
    public function swapped(bool $deep): array|string
    {
        return $deep ? ['a' => 1] : 'a';
    }

    /** @return ($deep is not true ? string : array<string, int>) */
    public function wider(bool $deep): array|string
    {
        return $deep ? ['a' => 1] : 'a';
    }

    /** @return ($deep is true ? array<string, positive-int> : non-empty-string) */
    public function negated(bool $deep): array|string
    {
        return $deep ? ['a' => 1] : 'a';
    }
}

/** @return array<string, int> */
function sums(Asked $asked): array
{
    return array_map(static fn (int $n): int => $n + 1, $asked->other(true));
}

try {
    sums(new Answered());
} catch (\TypeError $error) {
    echo $error->getMessage(), "\n";
}
