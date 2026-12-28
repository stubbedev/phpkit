<?php
declare(strict_types=1);
namespace SparedTargets;
interface Node { public function id(): string; }
final class Leaf implements Node { public function __construct(private string $id) {} public function id(): string { return $this->id; } }
final class Late { public function __construct(private Leafs $s) {} public function __destruct() { $this->s->v = 'late'; $this->s->n = 7; } }
final class Leafs { public mixed $v = null; public int $n = 0; /** @var array<int, mixed> */ public array $c = []; }

/** @param array<string, Node> $seen */
function filled(array $seen, string $k, callable $f): Node { if (!isset($seen[$k])) { $seen[$k] = new Leaf($k); } return $seen[$k]; }

/** @param array<int, mixed> $seen */
function computed(array $seen, int $k, Leafs $l): bool { $l->n = 0; if (!isset($seen[$k])) { $seen[$k] = make($k); } return $l->n === 0; }

/** @param array<int, mixed> $seen */
function early(array $seen, int $k, Leafs $l): bool { $l->n = 0; if (isset($seen[$k])) { return true; } $seen[$k] = make($k); return $l->n === 0; }

/** @param array<int, mixed> $seen */
function earlyOther(array $seen, int $k, Leafs $l): bool { $l->n = 0; if (isset($seen[$k])) { return true; } $k = 1; $seen[$k] = 3; return $l->n === 0; }

/** @param array<int, mixed> $seen */
function byRef(array &$seen, int $k, Leafs $l): bool { $l->n = 0; if (isset($seen[$k])) { return true; } $seen[$k] = make($k); return $l->n === 0; }

/** @param array<int, mixed> $seen */
function byRefPlain(array &$seen, int $k, Leafs $l): bool { $l->n = 0; if (isset($seen[$k])) { return true; } $seen[$k] = true; return $l->n === 0; }

function saved(Leafs $o, Leafs $l): bool { $l->n = 0; $old = $o->v; $o->v = 5; $same = $l->n === 0; $o->v = $old; return $same; }

function savedOver(Leafs $o, Leafs $l): bool { $l->n = 0; $old = $o->v; $old = null; $o->v = 5; return $l->n === 0; }

function make(int $k): int { return $k; }

/** @param array<int, string>|string $rules */
function wrapped(array|string $rules, Leafs $l): bool { $l->n = 0; $rules = (array) $rules; return $l->n === 0; }

/** @param array<int, mixed>|string $rules */
function wrappedMixed(array|string $rules, Leafs $l): bool { $l->n = 0; $rules = (array) $rules; return $l->n === 0; }

function wrappedObject(array|object $rules, Leafs $l): bool { $l->n = 0; $rules = (array) $rules; return $l->n === 0; }

function listed(mixed $one, Leafs $l): bool { $l->n = 0; $one = [$one]; return $l->n === 0; }

function listedNot(mixed $one, Leafs $l): bool { $l->n = 0; $one = ['x']; return $l->n === 0; }

function savedBefore(Leafs $o, Leafs $l, bool $c): bool { $l->n = 0; if ($c) $old = $o->v; $o->v = 5; return $l->n === 0; }

function savedOtherwise(Leafs $o, Leafs $l, bool $c): bool { $l->n = 0; if ($c) $old = $o->v; else $o->v = 5; return $l->n === 0; }
