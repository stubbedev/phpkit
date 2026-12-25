<?php

namespace ThrowingHooks;

final class Hooked
{
    private int $kept = 0;

    public int $read {
        /** @throws \RuntimeException */
        get {
            if ($this->kept > 1) {
                throw new \RuntimeException('x');
            }

            return $this->read;
        }
    }

    public int $written = 0 {
        /** @throws \LogicException */
        set {
            if ($value > 1) {
                throw new \LogicException('x');
            }
            $this->written = $value;
        }
    }

    public int $both {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
        /** @throws \LogicException */
        set => throw new \LogicException('x');
    }

    public int $undeclared {
        get => throw new \ValueError('x');
    }

    public int $otherDeclared {
        /** @throws \RuntimeException */
        get {
            throw new \LogicException('x');
        }
    }

    public int $never {
        /** @throws void */
        get => 1;
    }

    public function up(): void
    {
        $this->kept = 2;
    }
}

function reads(Hooked $h): int
{
    $h->up();

    return $h->read;
}

function writes(Hooked $h): void
{
    $h->written = 5;
}

function readsBoth(Hooked $h): int
{
    return $h->both;
}

function writesBoth(Hooked $h): void
{
    $h->both = 1;
}

function undeclared(Hooked $h): int
{
    return $h->undeclared;
}

function reach(Hooked $h): int
{
    return undeclared($h);
}

/** @throws \RuntimeException */
function declares(Hooked $h): int
{
    return $h->read;
}

function catches(Hooked $h): int
{
    try {
        $h->written = 5;
    } catch (\LogicException) {
        return 0;
    }

    return $h->written;
}

function neverThrows(Hooked $h): int
{
    return $h->never;
}
