<?php

declare(strict_types=1);

namespace ReferredRelease;

class Slot { public mixed $v = null; public mixed $w = null; /** @var array<array-key, mixed> */ public array $items = []; public static mixed $held = null; }

final class Late { public function __construct(private Slot $s) {} public function __destruct() { $this->s->v = 'late'; } }

final class LateItem { public function __construct(private Slot $s) {} public function __destruct() { $this->s->items['a'] = 'late'; } }

final class LateHeld { public function __destruct() { Slot::$held = 'late'; } }

function referred(): bool { $b = new Slot(); $r = &$b->v; $r = new Late($b); $r = 0; return $b->v === 0; }

function referredItself(): bool { $b = new Slot(); $r = &$b->v; $r = new Late($b); $r = 0; return $r === 0; }

function listRef(): bool { $b = new Slot(); $r = &$b->v; $r = new Late($b); [$r] = [0]; return $b->v === 0; }

function store(mixed &$r, Slot $b): bool { $r = new Late($b); $r = 0; return $r === 0; }

function byParameter(): bool { $b = new Slot(); return store($b->v, $b); }

function storeOther(mixed &$r, Slot $b): bool { $r = new Late($b); $r = 0; return $b->v === 0; }

function byParameterOther(): bool { $b = new Slot(); return storeOther($b->v, $b); }

function byStatic(): bool { $r = &Slot::$held; $r = new LateHeld(); $r = 0; return Slot::$held === 0; }

function byStaticItself(): bool { $r = &Slot::$held; $r = new LateHeld(); $r = 0; return $r === 0; }

function byGlobal(): bool { global $g; $b = new Slot(); $g = null; $b->v = &$g; $g = new Late($b); $g = 0; return $b->v === 0; }

function byGlobalItself(): bool { global $g; $b = new Slot(); $g = null; $b->v = &$g; $g = new Late($b); $g = 0; return $g === 0; }

function byItem(): bool { $b = new Slot(); $r = &$b->items['a']; $r = new LateItem($b); $r = 0; return $b->items['a'] === 0; }

function byItemItself(): bool { $b = new Slot(); $r = &$b->items['a']; $r = new LateItem($b); $r = 0; return $r === 0; }

function byForeach(): bool { $b = new Slot(); $b->items = ['a' => null]; foreach ($b->items as &$r) { $r = new LateItem($b); $r = 0; if ($r === 0) { return true; } } return false; }

function byForeachOther(): bool { $b = new Slot(); $b->items = ['a' => null]; foreach ($b->items as &$r) { $r = new LateItem($b); $r = 0; } unset($r); return $b->items['a'] === 0; }

function byCapture(): bool { $b = new Slot(); $r = &$b->v; $f = function () use (&$r, $b): bool { $r = new Late($b); $r = 0; return $r === 0; }; return $f(); }

function byCaptureOther(): bool { $b = new Slot(); $r = &$b->v; $f = function () use (&$r, $b): bool { $r = new Late($b); $r = 0; return $b->v === 0; }; return $f(); }

function byCaptureAfter(): bool { $b = new Slot(); $r = &$b->v; $f = function () use (&$r, $b): void { $r = new Late($b); $r = 0; }; $f(); return $r === 0; }

function twice(): bool { $b = new Slot(); $r = &$b->v; $q = &$r; $q = new Late($b); $r = 0; return $q === 0; }

function unsetOther(): bool { $b = new Slot(); $r = &$b->v; $b->w = new Late($b); $r = 0; $b->w = null; return $r === 0; }

function local(): bool { $x = new Late($b = new Slot()); $r = &$x; $b->v = 0; $r = 0; return $b->v === 0; }

function plain(): bool { $b = new Slot(); $b->v = 5; $b->v = 0; return $b->v === 0; }

function copied(): bool { $b = new Slot(); $k = new Late($b); $b->v = $k; $b->v = 0; return $b->v === 0; }

function caught(): bool { $b = new Slot(); $e = new Late($b); $b->v = 2; try { throw new \Exception(); } catch (\Exception $e) {} return $b->v === 2; }

function property(): bool { $b = new Slot(); $b->v = new Late($b); $b->v = 0; return $b->v === 0; }

function other(): bool { $b = new Slot(); $b->w = new Late($b); $b->v = 1; $b->w = 0; return $b->v === 1; }

function listed(): bool { $b = new Slot(); $b->v = new Late($b); [$b->v, $x] = [0, 1]; return $b->v === 0; }

function looped(): bool { $b = new Slot(); $i = new Late($b); $b->v = 2; foreach ([1] as $i) {} return $b->v === 2; }

function referredVariable(): bool { $b = new Slot(); $x = new Late($b); $r = &$x; $b->v = 0; $r = 0; return $b->v === 0; }

function keptBefore(): bool { $x = new Late($b = new Slot()); $b->v = 0; $x = 0; return $b->v === 0; }

function keptVariable(): bool { $b = new Slot(); $x = new Late($b); $b->v = 0; $x = 0; return $b->v === 0; }

function keptUnset(): bool { $b = new Slot(); $x = new Late($b); $b->v = 0; unset($x); return $b->v === 0; }

function keptReferred(): bool { $b = new Slot(); $x = new Late($b); $r = &$x; $b->v = 0; $x = 0; return $b->v === 0; }
