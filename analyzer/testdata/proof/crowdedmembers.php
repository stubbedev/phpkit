<?php

namespace Proof\CrowdedMembers;

final class Crowd
{
    public int $p01 = 0;
    public int $p02 = 0;
    public int $p03 = 0;
    public int $p04 = 0;
    public int $p05 = 0;
    public int $p06 = 0;
    public int $p07 = 0;
    public int $p08 = 0;
    public int $p09 = 0;
    public int $p10 = 0;
    public int $p11 = 0;
    public int $p12 = 0;
    public int $p13 = 0;
    public int $p14 = 0;
    public int $p15 = 0;
    public int $p16 = 0;
    public int $p17 = 0;
}

final class Node
{
    public int $held = 0;
    public int $kept = 0;

    public function held(): int
    {
        return $this->held;
    }
}

final class Sets
{
    public function __set(string $name, int $value): void
    {
        Written::$count = $value;
    }
}

final class Written
{
    public static Node $node;
    public static int $count = 0;

    public function property(Crowd $crowd, Node $a, Node $b): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        $a->held = 1;
        $a->kept = 1;
        $b->held = 2;
        if ($a->held === 1) {
            echo 'may be another object';
        }
        if ($a->kept === 1) {
            echo 'always';
        }
        if ($crowd->p01 === 1) {
            echo 'always';
        }
    }

    public function result(Crowd $crowd, Node $a, Node $b): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        if ($a->held() !== 1) {
            return;
        }
        $b->held = 2;
        if ($a->held() === 1) {
            echo 'may be another object';
        }
    }

    public function named(Crowd $crowd, Node $a, Node $b, string $name): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        if ($a->$name !== 1) {
            return;
        }
        $b->held = 2;
        if ($a->$name === 1) {
            echo 'may be another object';
        }
    }

    public function told(Crowd $crowd, Node $a, Node $b): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        $one = $a->held === 1;
        $b->held = 2;
        if ($one) {
            if ($a->held === 1) {
                echo 'may be another object';
            }
        }
    }

    /** @param array<int, int> $list */
    public function offset(Crowd $crowd, Node $a, Node $b, array $list): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        if ($list[$a->held] !== 1) {
            return;
        }
        $b->held = 2;
        if ($list[$a->held] === 1) {
            echo 'may be another offset';
        }
    }

    public function referred(Crowd $crowd, Node $a, Node $b): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        $slot = &$a->held;
        $slot = 1;
        $b->held = 2;
        if ($slot === 1) {
            echo 'may be another object';
        }
    }

    public function referredStatically(Crowd $crowd, Node $b): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        $slot = &self::$node->held;
        $slot = 1;
        $b->held = 2;
        if ($slot === 1) {
            echo 'may be another object';
        }
    }

    public function setStatically(Crowd $crowd, Sets $sets): void
    {
        $crowd->p01 = 1;
        $crowd->p02 = 2;
        $crowd->p03 = 3;
        $crowd->p04 = 4;
        $crowd->p05 = 5;
        $crowd->p06 = 6;
        $crowd->p07 = 7;
        $crowd->p08 = 8;
        $crowd->p09 = 9;
        $crowd->p10 = 10;
        $crowd->p11 = 11;
        $crowd->p12 = 12;
        $crowd->p13 = 13;
        $crowd->p14 = 14;
        $crowd->p15 = 15;
        $crowd->p16 = 16;
        $crowd->p17 = 17;
        $slot = &self::$count;
        $slot = 1;
        $sets->held = 2;
        if ($slot === 1) {
            echo 'was set';
        }
    }
}
