<?php

declare(strict_types=1);

namespace App\Aliases;

final class Name
{
    public function __construct(public readonly ?string $text)
    {
    }
}

final class Box
{
    public ?string $s = 'a';
    public ?Name $name = null;
    private ?string $own = 'b';

    public function get(): ?string
    {
        return $this->s;
    }

    public function clear(): void
    {
        $this->s = null;
    }

    public function kept(\Closure $f): int
    {
        if ($this->own === null) {
            return 0;
        }
        strtolower('A');
        run();
        return strlen($this->own);
    }

    public function shared(): int
    {
        if ($this->s === null) {
            return 0;
        }
        run();
        return strlen($this->s);
    }
}

class Open
{
    public function __construct(private ?string $s)
    {
    }

    public function get(): ?string
    {
        return $this->s;
    }

    /** @phpstan-pure */
    public function pure(): ?string
    {
        return $this->s;
    }
}

final class Other
{
    public ?string $s = 'a';
}

function run(): void
{
    $GLOBALS['box']->s = null;
}

function apart(Box $a, Other $b): int
{
    if ($a->s !== null) {
        $b->s = null;
        return strlen($a->s);
    }
    return 0;
}

function same(Box $a): int
{
    $b = $a;
    if ($a->s === null) {
        $b->s = 'text';
        return strlen($a->s);
    }
    return 0;
}

function readonlyKept(Name $name, Box $box): int
{
    if ($name->text === null || $box->name === null || $box->name->text === null) {
        return 0;
    }
    run();
    $length = strlen($name->text);
    return $length + strlen($box->name->text);
}

function getters(Box $a, Open $b): int
{
    if ($a->get() !== null) {
        $length = strlen($a->get());
    }
    if ($b->get() !== null) {
        $length = strlen($b->get());
    }
    if ($b->pure() !== null) {
        $length = strlen($b->pure());
    }
    return 0;
}

function written(Box $a, Box $b): int
{
    if ($a->get() !== null) {
        $b->s = null;
        return strlen($a->get());
    }
    return 0;
}

function mapped(Box $a): int
{
    if ($a->s !== null) {
        $lengths = array_map(strlen(...), ['a']);
        $length = strlen($a->s);
        $cleared = array_map(function (int $i) use ($a): int {
            $a->clear();
            return $i;
        }, $lengths);
        return $length + strlen($a->s);
    }
    return 0;
}

/** @return \Generator<int, int, mixed, void> */
function yielded(Box $a): \Generator
{
    if ($a->s !== null) {
        yield strlen($a->s);
        yield strlen($a->s);
    }
}

/** @param \Generator<int, int, mixed, void> $steps */
function walked(\Generator $steps, Box $a): int
{
    if ($a->s === null) {
        return 0;
    }
    foreach ($steps as $step) {
        echo strlen($a->s);
    }
    return strlen($a->s);
}

function later(Box $a): \Closure
{
    if ($a->s === null) {
        return fn(): int => 0;
    }
    return fn(): int => strlen($a->s);
}

function referenced(Box $a): int
{
    if ($a->s === null) {
        return 0;
    }
    $s = &$a->s;
    $s = null;
    return strlen($a->s);
}
