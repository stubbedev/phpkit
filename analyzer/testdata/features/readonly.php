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
