<?php

namespace Raisingconstructions;

class Documented
{
    /** @throws \InvalidArgumentException */
    public function __construct(int $a)
    {
        if ($a < 0) {
            throw new \InvalidArgumentException('negative');
        }
    }
}

final class Inherits extends Documented
{
    /** @inheritDoc */
    public function __construct(int $a)
    {
    }
}

final class Plain
{
    public function __construct(public int $a)
    {
    }
}

final class Validated
{
    public function __construct(int $a)
    {
        if ($a < 0) {
            throw new \InvalidArgumentException('negative');
        }
    }
}

/** @phpstan-pure */
function divide(int $a): int
{
    return intdiv(10, $a);
}

/** @param class-string<Documented> $documented */
function constructed(string $documented): void
{
    new Documented(1);
    new Inherits(1);
    new Validated(1);
    new $documented(1);
    new \DateTimeImmutable('now');
    new Plain(1);
    new \Exception('a');
    new \SplObjectStorage();
}
