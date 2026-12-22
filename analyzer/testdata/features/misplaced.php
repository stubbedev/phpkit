<?php

namespace Features\Misplaced;

class Alone
{
    public function assigned(): void
    {
        $this = 1;
        [$this] = [1];
        foreach ([1] as $this) { echo 1; }
    }

    public function removed(): void
    {
        global $this;
        static $this;
    }

    public function returned(): parent
    {
        return parent::returned();
    }

    public function taken(?parent $p): void
    {
        echo parent::class;
        new parent();
    }

    public function __construct(): void
    {
        $f = function () use ($this) { return 1; };
        $f();
    }
}

trait Borrowed
{
    public function own(?parent $p): ?parent
    {
        return $p;
    }
}

class Root
{
}

class Borrower extends Root
{
    use Borrowed;
}

function named($this, $_GET, $a, $a): void
{
    $f = function ($b) use ($b, $_POST) { return $b; };
    $f(1);
}

function statics(): void
{
    static $a = 1;
    $f = function (): void { static $a = 3; echo $a; };
    $f();
    echo $a;
}

function outside(int $i): void
{
    while ($i--) {
        switch ($i) {
            case 1:
                break 2;
            case 2:
                continue 3;
        }
    }
    if ($i > 5) {
        break;
    }
    continue;
}

function jumps(int $i): void
{
    if ($i === 1) {
        goto missing;
    }
    while ($i--) {
        echo 1;
        goto after;
    }
    after:
    echo 2;
    $f = function (): void { goto after; after: echo 4; };
    $f();
}
