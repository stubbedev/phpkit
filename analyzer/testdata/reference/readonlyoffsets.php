<?php

namespace ReadonlyOffsets;

class U
{
}
class N
{
    public function __construct(public readonly ?U $as = null, private readonly array $xs = [])
    {
        $this->as = $as;
    }

    public function drop(): void
    {
        unset($this->xs['a']);
    }
}

class D
{
    /** @readonly */
    public ?U $a;
    /**
     * @readonly
     * @var array<string, int>
     */
    public array $xs;

    public function __construct(/** @readonly */ public ?U $as = null)
    {
        $this->a = $as;
        $this->a = $as;
        $this->as = $as;
        $this->xs = [];
    }

    public function drop(): void
    {
        unset($this->xs['a']);
        unset($this->a);
        $this->xs['b'] = 1;
    }
}

function outside(D $d): void
{
    unset($d->xs['a']);
    unset($d->a);
}

/** @psalm-immutable */
class Pr
{
    public function __construct(public string $as = 'o', public ?U $type = null)
    {
        $this->type = self::norm($type);
    }

    private static function norm(?U $x): ?U
    {
        return $x;
    }
}
