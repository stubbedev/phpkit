<?php

namespace HookConversions;

final class Speaks
{
    public function __construct(private \Closure $call)
    {
    }

    public function __toString(): string
    {
        ($this->call)();
        return 'a';
    }
}

final class Hooked
{
    public string $written = '';

    public string $joined {
        get => 'x' . $this->speaks;
    }

    public string $returned {
        get => $this->speaks;
    }

    public string $block {
        get {
            return $this->speaks;
        }
    }

    public int $plain {
        get => $this->count + 1;
    }

    public string $compares {
        set => $this->speaks == $value ? 'same' : 'other';
    }

    public string $sets {
        set {
            $this->sets = $this->speaks;
        }
    }

    public function __construct(private Speaks $speaks, private int $count = 0)
    {
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function joined(int &$n, Hooked $h): void
{
    $n = 5;
    $x = $h->joined;
    show($n === 5);
}

function returned(int &$n, Hooked $h): void
{
    $n = 5;
    $x = $h->returned;
    show($n === 5);
}

function block(int &$n, Hooked $h): void
{
    $n = 5;
    $x = $h->block;
    show($n === 5);
}

function plain(int &$n, Hooked $h): void
{
    $n = 5;
    $x = $h->plain;
    show($n === 5);
}

function compares(int &$n, Hooked $h): void
{
    $n = 5;
    $h->compares = 'b';
    show($n === 5);
}

function sets(int &$n, Hooked $h): void
{
    $n = 5;
    $h->sets = 'b';
    show($n === 5);
}

$n = 5;
$h = new Hooked(new Speaks(function () use (&$n): void {
    $n = 0;
}));
joined($n, $h);
returned($n, $h);
block($n, $h);
plain($n, $h);
compares($n, $h);
sets($n, $h);
