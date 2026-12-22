<?php

namespace Features\Readonlys;

use function PHPStan\dumpType;

class Props
{
    public readonly int $id;
    public readonly ?string $name;

    public function __construct(int $id)
    {
        $this->id = $id;
        $this->name = null;
        dumpType($this->id);
        dumpType($this->name);
    }

    public function change(): void
    {
        $this->id = 5;
    }
}

function change(Props $props): void
{
    $props->id = 5;
    dumpType($props->id);
    dumpType($props->name);
}

readonly class Whole
{
    public function __construct(public int $id, protected array $list)
    {
        dumpType($this->id);
    }

    public function write(): void
    {
        $this->id = 1;
    }
}

class ExtendsReadonly extends Whole
{
}

readonly class ExtendsMutable extends Mutable
{
}

class Mutable
{
    public int $id = 1;
}

class OverridesMutable extends Mutable
{
}

class OverridesReadonly extends Props
{
    public int $id;
}

function whole(Whole $whole): void
{
    $whole->id = 5;
    dumpType($whole->id);
    $whole->extra = 5;
}

final class Written
{
    public readonly int $n;
    /** @var array<int, int> */
    public readonly array $list;

    public function __construct()
    {
        $this->n = 1;
        $this->list = [1];
    }

    public function change(): void
    {
        $this->n++;
        $this->list[] = 2;
        unset($this->n);
        unset($this->list[0]);
        $held = &$this->n;
        sort($this->list);
    }

    public function __clone()
    {
        $this->n = 5;
    }
}

function writtenOutside(Written $w): void
{
    $w->n++;
    $w->list[] = 2;
    unset($w->list[0]);
    $held = &$w->n;
    [$w->n] = [1];
    foreach ([1] as $w->n) {
        echo 1;
    }
}

class Late
{
    public readonly int $never;
    public readonly int $sometimes;
    public readonly int $early;
    public readonly int $twice;

    public function __construct(bool $b)
    {
        if ($b) {
            $this->sometimes = 1;
        }
        echo $this->early;
        $this->early = 1;
        $this->twice = 1;
        $this->twice = 2;
    }
}

class Settled
{
    public readonly int $id;

    public function __construct(bool $b)
    {
        if ($b) {
            $this->id = 1;
            return;
        }
        $this->init();
    }

    private function init(): void
    {
        $this->id = 2;
    }
}
