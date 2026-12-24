<?php

namespace Templatebounds;

class A
{
    public int $v = 0;
}
class B extends A
{
}
class C extends A
{
}
class D
{
}

/** @template TF of B|C|D */
abstract class Holder
{
    /** @var TF */
    protected $function;

    /** @param TF $function */
    public function __construct($function)
    {
        $this->function = $function;
    }

    public function run(int $n): void
    {
        takes($n === 1 ? $this->function : null);
        needs($this->function);
    }
}

function takes(?B $b): void
{
    echo $b === null ? 1 : 2;
}

function needs(B|C $b): void
{
    echo $b->v;
}

class Base
{
    /** @phpstan-assert-if-true class-string $name */
    public function exists(string $name): bool
    {
        return class_exists($name);
    }
}

/** @return array<lowercase-string, true> */
function names(): array
{
    return ['a' => true];
}

/** @return array<lowercase-string, true> */
function unknown(Base $c): array
{
    return array_filter(names(), static fn(bool $_, string $class): bool => !$c->exists($class), ARRAY_FILTER_USE_BOTH);
}

/** @param lowercase-string $l */
function direct(Base $c, string $l): bool
{
    return !$c->exists($l);
}
