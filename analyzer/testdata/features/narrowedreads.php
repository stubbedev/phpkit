<?php

namespace Narrowedreads;

use function PHPStan\dumpType;

class Holder
{
    public ?string $name = null;
    /** @var array<string, int>|null */
    public ?array $map = null;
    /** @var list<string> */
    public array $items = [];

    public function key(): string { return 'a'; }

    public function coalesce(): string
    {
        $x = $this->name ?? 'x';
        dumpType($this->name);
        dumpType($x);
        $this->name ??= 'y';
        dumpType($this->name);
        return $this->name;
    }

    public function isNull(): string
    {
        if (is_null($this->name)) {
            dumpType($this->name);
            return '';
        }
        dumpType($this->name);
        return $this->name;
    }

    public function notNull(Holder $o): string
    {
        if (! is_null($o->name) && $o->name !== '') {
            dumpType($o->name);
        }
        if (is_null($o->name) || $o->name === '') {
            return '';
        }
        dumpType($o->name);
        return $o->name;
    }

    public function writes(): void
    {
        $this->map[$this->key()] = 1;
        dumpType($this->map);
        dumpType($this->map[$this->key()]);
        $this->map['b'] ??= 2;
        dumpType($this->map);
        dumpType($this->map['b']);
    }
}

/**
 * @param list<int> $l
 * @param non-empty-list<int> $n
 * @param array<int> $a
 * @param array<string, int> $m
 */
function counts(array $l, array $n, array $a, array $m): void
{
    if (count($l) === 2) {
        dumpType($l);
        dumpType($l[1]);
        [$x, $y] = $l;
        dumpType($y);
    }
    if (count($l) !== 3) {
        return;
    }
    dumpType($l);
    if (count($n) === 1) { dumpType($n); }
    if (count($a) === 2) { dumpType($a); }
    if (count($m) === 2) { dumpType($m); }
    if (count($n) > 2) { dumpType($n); }
    if (2 === count($n)) { dumpType($n); pair($n); }
    if (sizeof($n) === 2) { dumpType($n); }
    if (count($n) == 2) { dumpType($n); }
    if (count($n) >= 2) { dumpType($n); }
    if (count($n) < 3) { dumpType($n); }
    switch (count($n)) { case 2: dumpType($n); break; case 3: dumpType($n); }
    $r = match (count($n)) { 2 => dumpType($n), default => dumpType($n) };
    $c = count($n);
    if ($c === 2) { dumpType($n); }
    $parts = explode(':', 'a:b' . $x);
    if (count($parts) === 2) { dumpType($parts); }
}

/** @param array{int, int} $p */
function pair(array $p): void {}

/** @param array{0: int, 1?: int} $p */
function atLeast(array $p): void {}

/** @param non-empty-list<int> $n
 * @param list<int> $l
 * @param non-empty-list<string> $s */
function passes(array $n, array $l, array $s): void
{
    pair($n);
    pair($l);
    pair($s);
    atLeast($n);
}

/** @param array<string, array<int, string>> $deep */
function offsets(array $deep, string $k, int $i, mixed $m, ?string $nk, float $f, bool $b): void
{
    if (isset($deep[$k][$i])) {
        dumpType($deep[$k]);
        dumpType($deep[$k][$i]);
        dumpType($deep);
    }
    $a = [];
    $a[$k] = 1;
    dumpType($a);
    $a[$i] = 'x';
    dumpType($a);
    $b1 = [$nk => 1];
    dumpType($b1);
    $c = [$f => 1, $b => 2];
    dumpType($c);
    $d = [];
    $d[$m] = 1;
    dumpType($d);
    $d['z'] = 2;
    dumpType($d);
    dumpType($d['z']);
    if (array_key_exists($k, $deep)) { dumpType($deep[$k]); dumpType($deep); }
    foreach ($deep as $key => $v) { dumpType($deep[$key]); $deep[$key][] = 'q'; dumpType($deep[$key]); }
    dumpType($deep);
    unset($d['z']);
    dumpType($d);
}
