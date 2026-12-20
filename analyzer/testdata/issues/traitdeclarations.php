<?php

namespace App\TraitDeclarations;

trait Iterating
{
    /** @var \ArrayAccess<int, string> */
    public $typed;

    /** @var \ArrayAccess */
    public $bare;

    public function iterate(): \IteratorAggregate
    {
        return new \ArrayObject();
    }

    public function missing(Absent $absent): void
    {
    }
}

class First
{
    use Iterating;
}

class Second
{
    use Iterating;

    /** @return \IteratorAggregate<int, string> */
    public function iterate(): \IteratorAggregate
    {
        return new \ArrayObject();
    }
}
