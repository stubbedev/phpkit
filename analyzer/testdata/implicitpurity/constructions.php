<?php

namespace App\Constructions;

final class Plain
{
}

final class Declared
{
    /** @phpstan-pure */
    public function __construct(public int $x)
    {
    }
}

final class Asserting
{
    /**
     * @phpstan-pure
     * @phpstan-assert positive-int $x
     */
    public function __construct(int $x)
    {
    }
}

final class Throwing
{
    /**
     * @phpstan-pure
     * @throws \RuntimeException
     */
    public function __construct()
    {
    }
}

final class Impure
{
    /** @phpstan-impure */
    public function __construct()
    {
    }
}

function make(): int
{
    return 1;
}

function run(): void
{
    new Plain();
    new \stdClass();
    new Declared(1);
    new Asserting(1);
    new Throwing();
    new Impure();
    new Plain(make());
    new \ArrayObject([]);
    $kept = new Plain();
}
