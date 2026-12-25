<?php

declare(strict_types=1);

namespace PsalmStrict\OverfedMixed;

final class Sent
{
    public function defaulted(mixed $test, int $value): mixed
    {
        $test = $test ?: static fn (): bool => true;

        return $test($value);
    }

    public function branched(mixed $test, bool $any, int $value): mixed
    {
        if ($any) {
            $test = static fn (int $given): bool => $given > 0;
        }

        return $test($value, $value);
    }

    public function fitting(mixed $test, int $value): mixed
    {
        $test = $test ?: static fn (int $given): bool => $given > 0;

        return $test($value);
    }

    public function replaced(mixed $test, int $value): mixed
    {
        $test = $test ?: static fn (): bool => true;
        $test = $test instanceof \Closure ? null : $test;

        return $test($value);
    }

    public function named(mixed $test): mixed
    {
        $test = $test ?: static fn (): bool => true;

        return $test->name();
    }
}
