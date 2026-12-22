<?php

namespace Rules\VarTags;

final class Source {
    /** @return list<string> */
    public function names(): array { return ['a']; }
    /** @return non-empty-string */
    public function name(): string { return 'a'; }
    /** @return array<string, int> */
    public function map(): array { return []; }
    /** @return \ArrayObject<int, string> */
    public function object(): \ArrayObject { return new \ArrayObject(['a']); }
    /** @return int|string */
    public function either() { return 1; }
    /** @return mixed */
    public function any() { return 1; }
    /** @var array<int, Source> */
    public array $all = [];
}

function tags(Source $s): void
{
    /** @var list<int> $a */
    $a = $s->names();
    /** @var list<non-empty-string> $b */
    $b = $s->names();
    /** @var string $c */
    $c = $s->name();
    /** @var 'x' $d */
    $d = $s->name();
    /** @var array<int, int> $e */
    $e = $s->map();
    /** @var array<string, string> $f */
    $f = $s->map();
    /** @var \ArrayObject<int, int> $g */
    $g = $s->object();
    /** @var float $h */
    $h = $s->either();
    /** @var int $i */
    $i = $s->either();
    /** @var int $j */
    $j = $s->any();
    /** @var array<int, string> $k */
    $k = $s->all;
    /** @var list<Source> $l */
    $l = $s->all;
    /** @var ''|'0' $m */
    $m = $s->name();
    /** @var int $n */
    foreach ($s->names() as $n) {
        echo $n;
    }
    /** @var int $o */
    foreach ($s->names() as $o => $p) {
        echo $o, $p;
    }
    /** @var list<int> $q */
    [$q] = [$s->names()];
    echo count($a), count($b), $c, $d, count($e), count($f), count($g), $h, $i, $j, count($k), count($l), $m, count($q);
}

/** @return list<string> */
function returned(Source $s): array
{
    /** @var list<int> */
    return $s->names();
}

/** @param array<int, string> $names */
function iterated(array $names): void
{
    /** @var int $name */
    foreach ($names as $name) {
        echo $name;
    }
    /** @var string $key */
    foreach ($names as $key => $name) {
        echo $key, $name;
    }
    /** @var lowercase-string $lower */
    $lower = strtolower(Source::class);
    echo $lower;
}

abstract class Level
{
    /** @var int */
    public const LEVEL = -1;
}

function level(string $kind): int
{
    $name = 'Rules\\VarTags\\' . $kind;
    if (!class_exists($name) || !is_a($name, Level::class, true)) {
        return 0;
    }
    /** @var int $level */
    $level = $name::LEVEL;
    return $level;
}
