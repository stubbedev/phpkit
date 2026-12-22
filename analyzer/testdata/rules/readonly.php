<?php

namespace ReadonlyRules;

class NoConstructor
{
    public readonly int $a;
    protected readonly int $b;
    private readonly int $c;
    /** @readonly */
    public int $d;
    /** @readonly */
    public $untyped;
    public int $plain;

    public function read(): int
    {
        return $this->c;
    }

    public function fill(): void
    {
        $this->b = 1;
    }
}

class Assigned
{
    public readonly int $a;
    public readonly int $viaHelper;
    public readonly int $never;
    /** @readonly */
    public int $doc;
    /**
     * @readonly
     * @phpstan-allow-private-mutation
     */
    public int $mutable;

    public function __construct(self $other, public readonly int $promoted)
    {
        $this->a = 1;
        $this->help();
        $this->doc = 1;
        $this->mutable = 1;
        $other->doc = 2;
        $other->a = 3;
    }

    private function help(): void
    {
        $this->viaHelper = 1;
        $this->doc = 4;
    }

    public function change(self $other): void
    {
        $this->a = 2;
        $other->a = 2;
        $this->doc = 2;
        $other->doc = 2;
        $this->mutable = 2;
        $this->doc++;
        $ref = &$this->a;
        $docRef = &$this->doc;
        sort($this->list);
        foreach ([1] as $this->a) {
        }
    }

    /** @var list<int> */
    public readonly array $list;

    public function __unserialize(array $data): void
    {
        $this->a = 1;
    }

    public function __clone()
    {
        $this->doc = 5;
    }
}

class Child extends Assigned
{
    public function write(): void
    {
        $this->doc = 6;
    }
}

function outside(Assigned $a): void
{
    $a->doc = 7;
    $a->a = 8;
}

/** @immutable */
class Frozen
{
    public int $x = 1;
    public int $y;

    public function set(): void
    {
        $this->x = 2;
    }
}

abstract class Base
{
    public readonly int $z;
}

trait Mixed_
{
    public readonly int $inTrait;
}

class UsesMixed
{
    use Mixed_;
}
