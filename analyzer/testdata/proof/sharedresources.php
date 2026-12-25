<?php

namespace SharedResources;

/** @return resource */
function open()
{
    $h = fopen('php://memory', 'r');
    if ($h === false) {
        throw new \RuntimeException();
    }
    return $h;
}

function aliased(): void
{
    $a = open();
    $b = $a;
    fclose($a);
    fwrite($b, 'x');
}

function reversed(): void
{
    $a = open();
    $b = $a;
    fclose($b);
    fwrite($a, 'x');
    fclose($a);
}

final class Holder
{
    /** @var resource */
    public $h;

    public function __construct()
    {
        $this->h = open();
    }

    public function run(): void
    {
        $h = $this->h;
        fclose($h);
        fwrite($this->h, 'x');
    }

    public function other(): void
    {
        $h = $this->h;
        fclose($this->h);
        fwrite($h, 'x');
    }
}

function either(bool $b): void
{
    $x = open();
    $y = open();
    $z = $b ? $x : $y;
    fclose($z);
    fwrite($x, 'x');
}

// silent from here
function reopened(): void
{
    $a = open();
    $b = $a;
    $a = open();
    fclose($a);
    fwrite($b, 'x');
}

function replaced(): void
{
    $a = open();
    $b = $a;
    fclose($a);
    $b = open();
    fwrite($b, 'x');
}

function apart(): void
{
    $a = open();
    $b = open();
    fclose($a);
    fwrite($b, 'x');
}

function checked(): void
{
    $a = open();
    $b = $a;
    fclose($a);
    if (is_resource($b)) {
        fwrite($b, 'x');
    }
    echo get_resource_type($b);
}

final class Reopens
{
    /** @var resource */
    private $h;

    public function __construct()
    {
        $this->h = open();
    }

    private function reopen(): void
    {
        $this->h = open();
    }

    public function renewed(): void
    {
        $h = $this->h;
        fclose($h);
        $this->reopen();
        fwrite($this->h, 'x');
    }
}

/**
 * @param resource|closed-resource $h
 * @param-out resource $h
 */
function reopen(&$h): void
{
    $h = open();
}

function byReference(): void
{
    $a = open();
    $b = $a;
    fclose($b);
    reopen($a);
    fwrite($a, 'x');
}

function byClosure(): void
{
    $a = open();
    $f = function () use (&$a): void {
        $a = open();
    };
    fclose($a);
    $f();
    fwrite($a, 'x');
}

function closedByClosure(): void
{
    $a = open();
    $f = function () use ($a): void {
        fclose($a);
    };
    $f();
    fwrite($a, 'x');
}

function referred(): void
{
    $a = open();
    $b = &$a;
    fclose($a);
    $b = open();
    fwrite($a, 'x');
}

function eitherReplaced(bool $c): void
{
    $a = open();
    if ($c) {
        fclose($a);
        $a = open();
    }
    fwrite($a, 'x');
}

function eitherLeft(bool $c): void
{
    $a = open();
    if ($c) {
        fclose($a);
        return;
    }
    fwrite($a, 'x');
}

function eachOpened(int $n): void
{
    for ($i = 0; $i < $n; $i++) {
        $h = open();
        fwrite($h, 'x');
        fclose($h);
    }
}

/** @param list<resource> $all */
function eachGiven(array $all): void
{
    foreach ($all as $h) {
        fwrite($h, 'x');
        fclose($h);
    }
}
