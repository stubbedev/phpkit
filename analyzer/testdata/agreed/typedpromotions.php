<?php
namespace Agreed\Typedpromotions;

class Node {}
class Leaf extends Node {}

class Maker
{
    public function __construct(
        /** @var class-string<Node> */
        private string $class,
    ) {}

    public function make(): Node { return new ($this->class)(); }
}

class Unsaid extends Maker
{
    public function __construct(string $class)
    {
        \Agreed\shown($class);
        parent::__construct($class);
    }
}

class Said extends Maker
{
    /** @param class-string<Node> $class */
    public function __construct(string $class, public readonly int $depth = 0)
    {
        \Agreed\shown($class);
        parent::__construct($class);
    }
}

class Documented
{
    /** @param class-string<Node> $class */
    public function __construct(protected string $class) {}
}

class Following extends Documented
{
    public function __construct(string $class)
    {
        \Agreed\shown($class);
        parent::__construct($class);
    }
}

class Inheriting extends Maker {}

function made(): void
{
    new Maker(Leaf::class);
    new Unsaid(Leaf::class);
    new Said(Leaf::class, 2);
    new Following(Leaf::class);
    new Inheriting(Leaf::class);
}

function mistaken(string $any): void
{
    new Maker($any);
    new Unsaid($any);
    new Said($any);
    new Following($any);
    new Inheriting($any);
}
