<?php

namespace Features\Visibility;

use function PHPStan\dumpType;

class Asymmetric
{
    public private(set) int $a = 1;
    public protected(set) string $b = 'b';
    protected private(set) int $c = 1;
    private(set) int $short = 1;
    public private(set) array $list = [];
    public public(set) readonly int $open;

    public function __construct(public private(set) int $promoted, protected(set) string $second)
    {
        $this->a = 2;
        $this->open = 1;
    }
}

class Child extends Asymmetric
{
    public function write(): void
    {
        $this->a = 5;
        $this->b = 'c';
        $this->c = 5;
        dumpType($this->a);
        dumpType($this->c);
        $this->promoted = 1;
        $this->second = 'x';
    }
}

function outside(Asymmetric $x): void
{
    dumpType($x->a);
    dumpType($x->short);
    dumpType($x->promoted);
    dumpType($x->list);
    $x->a = 5;
    $x->b = 'x';
    $x->short = 2;
    $x->promoted = 5;
    $x->second = 'a';
    [$x->a, $x->b] = [1, 'c'];
    foreach ([1] as $x->a) {
    }
}

class Wider extends Asymmetric
{
    public int $b = 1;
}

class Narrower
{
    public int $n = 1;
}

class NarrowerChild extends Narrower
{
    public private(set) int $n = 1;
}

class FinalSet extends Asymmetric
{
    public private(set) int $a = 1;
}

function modifies(Asymmetric $a): void
{
    $a->a++;
    unset($a->a);
    $held = &$a->a;
    [$a->a] = [1];
}

final class PrivateList
{
    /** @var array<int, int> */
    public private(set) array $list = [];

    public function add(): void
    {
        $this->list[] = 1;
        unset($this->list[0]);
    }
}

function modifiesList(PrivateList $p): void
{
    $p->list[] = 1;
    $p->list[0] = 1;
    unset($p->list[0]);
    sort($p->list);
}

function unsetsFinal(Asymmetric $a): void
{
    unset($a->a);
}
