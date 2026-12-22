<?php

namespace App\NullableDocs;

interface I {} class A implements I {} class B {}

/** @return string */
function lost(): ?string { return null; }

/** @return string */
function united(): string|int { return 1; }

/**
 * @template T of object
 * @param T $x
 * @return T
 */
function same(?object $x): ?object
{
    if ($x === null) { return null; }
    return $x;
}

/**
 * @template T
 * @param T $x
 * @return T
 */
function any(?string $x): ?string { return null; }

/** @return ($x is null ? 'a' : 'b') */
function cond(?string $x): ?string { return null; }

/** @phpstan-type Name non-empty-string */
class P
{
    /** @var string */
    public ?string $a = null;
    /** @var string */
    public string|int $b = 1;
    /** @var Name */
    public ?string $n = null;
    /** @param string $p */
    public function __construct(public ?string $p = null) {}
    /** @return static */
    public static function make(): ?static { return null; }
    /** @return Name */
    public function name(): ?string { return null; }
    /** @return list<Name> */
    public function names(): ?array { return null; }
}
class Q extends P
{
    public ?string $a = null;
    public function name(): ?string { return null; }
    public static function make(): ?static { return null; }
}
/** @extends \ArrayIterator<int, string> */
class Av extends \ArrayIterator
{
    public function current(): ?string { return null; }
}
class El extends \SimpleXMLElement
{
    public function key(): string { return 'a'; }
    public function current(): ?\SimpleXMLElement { return null; }
}
/** @param P $p @param string $s */
function f(P $p, Q $q, ?string $s, A $a, Av $av): void
{
    $p->a = null; $p->b = 3; $p->n = null; new P(null);
    var_dump(same($a)); var_dump(same(null)); var_dump(any('a')); var_dump(cond('a')); var_dump($p->n); var_dump($p->name()); var_dump($q->a); var_dump($q->name()); var_dump(Q::make()); var_dump($p->names());
    var_dump($av->current());
    strlen(lost()); strlen($p->a); strlen($q->name()); strlen(united());
    if ($p->a === null) { echo 'a'; }
    $fn = lost(...); strlen($fn());
    var_dump(array_map('App\NullableDocs\lost', [1]));
}
