<?php

declare(strict_types=1);

namespace PsalmStrict\OverfedCallables;

final class Sequence
{
    public function __invoke(): int
    {
        return 1;
    }
}

final class Calls
{
    public function defaulted(?callable $test, int $value): mixed
    {
        $test ??= static fn (): bool => true;

        return $test($value);
    }

    public function named(\Closure|string $test, object $value): mixed
    {
        $test = $test instanceof \Closure ? $test : static fn (object $given): bool => $given::class === $test;

        return $test($value, 1);
    }

    public function invoked(\Closure|Sequence $test): mixed
    {
        return $test(1, 2);
    }

    public function fitting(?callable $test, int $value): mixed
    {
        $test ??= static fn (int $given): bool => $given > 0;

        return $test($value);
    }

    public function variadic(?\Closure $test, int $value): mixed
    {
        $test ??= static fn (int ...$given): int => count($given);

        return $test($value, $value);
    }

    public function plain(callable|\Closure $test, int $value): mixed
    {
        return $test($value, $value);
    }

    /** @param list<int> $values */
    public function spread(?callable $test, array $values): mixed
    {
        $test ??= static fn (): bool => true;

        return $test(...$values);
    }
}
