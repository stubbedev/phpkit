<?php

namespace EmptyConstructor;

class Empty1
{
    public function __construct()
    {
    }
}

final class Assigns
{
    private int $x;

    public function __construct()
    {
        $this->x = 1;
    }

    public function x(): int
    {
        return $this->x;
    }
}

final class Promoted
{
    public function __construct(public int $x)
    {
    }
}

final class Echoes
{
    public function __construct()
    {
        echo 1;
    }
}

class Parent1
{
    public function __construct()
    {
    }
}

final class Child1 extends Parent1
{
}

final class Child2 extends Parent1
{
    public function __construct()
    {
        parent::__construct();
    }
}

final class NoConstructor
{
}

function make(): void
{
    new Empty1();
    new Assigns();
    new Promoted(1);
    new Echoes();
    new Child1();
    new Child2();
    new NoConstructor();
    new \ArrayObject();
}
