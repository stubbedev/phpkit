<?php

declare(strict_types=1);

namespace KeptByImplicitCalls;

final class Pure implements \Countable { /** @var int<0, max> */ public int $n = 0;
    /** @var array<string, int> */ private array $d = [];
    private int $w = 0;
    public int $twice { get => $this->n * 2; }
    public int $noted { get { $this->w++; return 1; } }
    public function __toString(): string { return 'b' . $this->n; }
    public function __get(string $k): int { return $this->d[$k] ?? 0; }
    public function count(): int { return $this->n; }
    public function __invoke(): int { return $this->n; }
}

final class Counted
{
    public int $n = 0;
    public int $other = 0;

    public function __toString(): string
    {
        $this->n++;

        return 'b';
    }
}

class Elsewhere
{
    public static int $held = 0;
}

class Statics
{
    public static int $held = 0;

    public static function unrelated(): bool
    {
        self::$held = 1;
        Elsewhere::$held = 5;

        return self::$held === 1;
    }
}

function show(bool $b): void
{
    echo $b ? 'yes' : 'no';
}

function kept(Pure $p): void
{
    $p->n = 1;
    echo "$p";
    show($p->n === 1);
    echo $p->zz;
    show($p->n === 1);
    echo count($p);
    show($p->n === 1);
    echo $p();
    show($p->n === 1);
    echo $p->twice;
    show($p->n === 1);
    echo $p->noted;
    show($p->n === 1);
}

function others(Counted $a, Counted $b): void
{
    $a->n = 1;
    $b->n = 1;
    $b->other = 1;
    echo $b;
    show($a->n === 1);
    show($b->other === 1);
    $b->n = 2;
    show($b->n === 2);
}
