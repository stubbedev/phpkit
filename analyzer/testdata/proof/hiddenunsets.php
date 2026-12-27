<?php

namespace Proof\HiddenUnsets;

class Asymmetric
{
    public private(set) int $a = 1;
    public protected(set) int $b = 1;
    public int $c = 1;

    public function own(self $other): void
    {
        unset($other->a);
    }
}

class Child extends Asymmetric
{
    public function gone(): void
    {
        unset($this->a);
    }
}

final class Closed
{
    public private(set) int $a = 1;
    public protected(set) int $b = 1;
    public int $c = 1;

    public function __unset(string $name): void
    {
    }
}

function outside(Asymmetric $open, Closed $closed): void
{
    unset($open->a);
    unset($open->b);
    unset($open->c);
    unset($closed->a);
    unset($closed->b);
    unset($closed->c);
}

function created(): void
{
    $created = new Asymmetric();
    unset($created->a);
    unset($created->b);
    unset($created->c);
}
