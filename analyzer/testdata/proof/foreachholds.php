<?php

namespace ForeachHolds;

final class D
{
  public static int $dead = 0;
  /** @var array<int, D> */ public array $l = [];
  public int $n = 0;
  public ?D $p = null;
  public function __destruct() { self::$dead++; echo 'd'; }
  public function w(): void { $this->n = 1; }
}
/** @param array<int, D> $l */
function called(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
    }
    return D::$dead === 0;
}

function property(D $o): bool
{
    D::$dead = 0;
    foreach ($o->l as $c) {
        $c->w();
        $o->l = [];
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function written(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        $c = new D;
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function writtenFirst(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c = new D;
        $c->w();
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function unsets(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $i => $c) {
        $c->w();
        unset($c);
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function referred(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        $r = &$c;
        $r = new D;
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function referredBefore(array $l): bool
{
    D::$dead = 0;
    $r = &$c;
    foreach ($l as $c) {
        $c->w();
        $r = new D;
    }
    return D::$dead === 0;
}

function byReference(): bool
{
    $l = [new D, new D];
    D::$dead = 0;
    foreach ($l as $i => &$c) {
        $c->w();
        unset($l[$i]);
    }
    return D::$dead === 0;
}

function byValueRemoved(): bool
{
    $l = [new D, new D];
    D::$dead = 0;
    $n = true;
    foreach ($l as $i => $c) {
        $c->w();
        unset($l[$i]);
        $n = $n && D::$dead === 0;
    }
    return $n;
}

function item(): bool
{
    $x = new D;
    $l = [&$x, new D];
    D::$dead = 0;
    $n = true;
    foreach ($l as $c) {
        $c->w();
        $n = $n && D::$dead === 0;
        $x = null;
    }
    return $n;
}

function itemPlain(): bool
{
    $x = new D;
    $l = [&$x, new D];
    D::$dead = 0;
    $n = true;
    foreach ($l as $c) {
        $n = $n && D::$dead === 0;
        $x = null;
    }
    return $n;
}

final class O { public ?D $a = null; public ?D $b = null; }
function object(O $o): bool
{
    $o->a = new D;
    $o->b = new D;
    D::$dead = 0;
    $n = true;
    foreach ($o as $c) {
        $n = $n && D::$dead === 0;
        $o->a = null;
    }
    return $n;
}

function writes(D &$d): void
{
    $d = new D;
}

/** @param array<int, D> $l */
function passed(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        writes($c);
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function lambda(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        (function () use (&$c) { $c = new D; })();
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function nested(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        foreach ([1] as $c) {
        }
    }
    return D::$dead === 0;
}

/** @param array<int, array<int, D>> $l */
function parts(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c[0]->w();
        $c[5] = new D;
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function clones(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        $c->p = new D;
    }
    return D::$dead === 0;
}

/** @param array<int, D> $l */
function propertyLet(array $l): bool
{
    D::$dead = 0;
    foreach ($l as $c) {
        $c->w();
        $c->p = null;
    }
    return D::$dead === 0;
}

interface Any { public function go(): int; }

final class Tree
{
    public ?Any $any = null;
    /** @var array<string, int>|null */
    private ?array $names = null;

    /** @param list<Tree> $children */
    public function __construct(private array $children) {}

    /** @return array<string, int> */
    public function names(): array
    {
        if ($this->names === null) {
            $this->names = [];
            foreach ($this->children as $child) {
                $this->names = array_merge($this->names, $child->names());
            }
        }

        return $this->names;
    }
}

function itemEmptied(): bool
{
    $x = new D;
    $l = [&$x, 5];
    D::$dead = 0;
    $died = 0;
    foreach ($l as $c) {
        $x = null;
        $died = D::$dead;
    }

    return $died === 0;
}
