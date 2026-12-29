<?php

namespace Undeclared\FailingDocumented;

final class Go { public function go(): int { return 1; } }

function needs($o) { return $o->go(); }

/** @param int $o */
function saysInt(Go|int $o) { return needs($o); }

/** @param int $o */
function onlySaid($o) { return needs($o); }

/** @return int */
function gives(bool $b): Go|int { return $b ? 1 : new Go(); }

function given() { return needs(gives(true)); }

function three() { return 3; }

function inferred() { return needs(three()); }

/** @param positive-int $n */
function half(int $n) { return intdiv(1, $n); }

/** @param Go $n */
function takesGo($n) { return is_int($n) ? $n + 1 : 0; }

function said() { takesGo(1); return static function () { half(0); }; }

/** @var array{a: int} $kept */
function missing(array $kept) { return needs($kept['a'] ?? new Go()); }

/** @param array<string, int> $all */
function item(array $all) { return needs($all['x']); }

function replaced(callable $unknown) { $o = 1; $unknown($o); return needs($o); }

class Holder { public $o = 1; /** @var int */ public Go|int $p = 1;
  function run(callable $f) { $this->o = 1; $f($this); return needs($this->o); }
  function documented() { return needs($this->p); } }

function byRef(array &$list, callable $f) { $list = [1]; $f(); return needs($list[0]); }

function overflow(int $n) { $m = PHP_INT_MAX; return floats($m + 1); }
function floats($f) { return $f % 2; }
