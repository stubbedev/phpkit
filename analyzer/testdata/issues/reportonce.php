<?php

namespace App\ReportOnce;

function quiet(): void {}

function caughtMissing(): void
{
    try {
        quiet();
    } catch (MissingA|MissingB|MissingC|MissingD|MissingE $e) {
    }
}

/** @template T */
class Box
{
    public function put(int $value): void {}

    /** @param static<int> $other */
    public function either(bool $own, $other): void
    {
        $target = $own ? $this : $other;
        $target->put('one');
    }
}

/** @template-covariant TValue */
final class Stream
{
    /** @param array<int, TValue>|iterable<int, TValue>|(\Closure(): TValue) $items */
    public function replace($items): void {}

    /** @return callable(TValue, TValue): bool */
    public function comparator(): callable
    {
        return static fn ($a, $b): bool => $a === $b;
    }
}
