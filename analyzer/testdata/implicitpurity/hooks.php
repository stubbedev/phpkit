<?php

namespace App\HookPurity;

final class Box
{
    public int $marked {
        /** @phpstan-impure */
        get => 3;
    }

    public int $quiet {
        get => 3;
    }

    public int $risky {
        /** @throws \RuntimeException */
        get => 3;
    }

    public int $guarded {
        /** @throws \RuntimeException */
        set {
            $this->guarded = $value;
        }
    }

    public function __construct(public int $promoted { /** @phpstan-impure */ get => 1; })
    {
    }

    public function marked(): int
    {
        return $this->marked;
    }

    public function quiet(): int
    {
        return $this->quiet;
    }

    public function risky(): int
    {
        return $this->risky;
    }

    public function promoted(): int
    {
        return $this->promoted;
    }
}

final class Setter
{
    public int $guarded {
        /** @throws \RuntimeException */
        set {
            $this->guarded = $value;
        }
    }

    public function __construct()
    {
        $this->guarded = 1;
    }
}

function discard(Box $b): void
{
    $b->marked();
    $b->quiet();
    $b->risky();
    $b->promoted();
    new Setter();
}

/** @param pure-callable(): int $f */
function takesPure(callable $f): int
{
    return $f();
}

function closures(Box $b): void
{
    takesPure(fn (): int => $b->marked);
    takesPure(fn (): int => $b->quiet);
}
