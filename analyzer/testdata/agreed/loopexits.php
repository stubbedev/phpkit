<?php
namespace Agreed\Loopexits;
class Post { }
class Reader { private bool $finished = false; private ?Post $last = null; /** @var Post */ private $current;
 public function read(): ?Post { $this->last = null; while (!$this->finished && is_null($this->last)) { $this->readLine(); } return $this->last; }
 /** @return Post */ public function documented() { $this->current = null; while (!$this->finished && is_null($this->current)) { $this->readLine(); } return $this->current; }
 private function readLine(): bool { if (rand()) { $this->last = new Post; $this->current = new Post; $this->finished = true; return false; } return true; } }
class Tokens { public ?int $at = null; public function next(): bool { $this->at = rand(); return true; } public function is(int $t): bool { return $this->at === $t; }
 public function nextIf(int $t): ?string { return rand() ? 'a' : null; } public function test(int $t): bool { return rand() > $t; } }
class Parser { public function __construct(private Tokens $tokens) {}
 private function match(int $t): bool { if (!$this->tokens->is($t)) { throw new \Exception; } return $this->tokens->next(); }
 /** @return list<int> */ public function items(): array { $v = [1]; while ($this->tokens->is(4)) { $this->match(4); if ($this->tokens->is(2)) { break; } $v[] = 2; } return $v; } }
function flagged(Tokens $s): int { $has = false; while (!$s->test(1)) { if ($s->nextIf(2)) { $has = true; } elseif ($has) { return 1; } else { echo 1; } } return 0; }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a1(array $p, array $a): void { foreach ($p as $i => $v) { echo $v->name; } if ($p) { echo $i; } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a2(array $p, array $a): void { foreach ($p as $i => $v) { echo $v->name; } if ($p && !isset($a[++$i])) { while (0 <= --$i) { unset($a[$i]); } } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a3(array $p, array $a): void { foreach ($p as $i => $v) { if (rand()) { continue; } if (rand()) { --$i; break; } } if ($p) { echo $i; } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a4(array $p, array $a): void { if (rand()) { array_pop($p); } foreach ($p as $i => $v) { if (rand()) { continue; } } if ($p) { echo $i; } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a5(array $p, array $a): void { foreach ($p as $i => $v) { foreach ($a as $b) { if (rand()) { continue 2; } $a[$i] = 1; } if (rand()) { continue; } $r = &$a[$i]; unset($r); } if ($p) { echo $i; } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a6(array $p, array $a): void { foreach ($p as $i => $v) { $f = function () use ($v) { return $v; }; $a[$i] = $f(); } if ($p) { echo $i; } }
/** @param list<\ReflectionParameter> $p @param array<int> $a */
function a7(array $p, array $a): void { foreach ($p as $i => $v) { if (rand()) { foreach ($a as $b) { if ($b) { $a[$i] = 1; continue 2; } } foreach ($a as $b) { continue 2; } } } if ($p) { echo $i; } }
/** @param array<int> $a */ function a8(\ReflectionMethod $m, array $a): void { $p = $m->getParameters(); if ($m->isVariadic()) { array_pop($p); } foreach ($p as $i => $v) { if (rand()) { continue; } if (rand()) { --$i; break; } } if ($p) { echo $i; } }
/** @param list<int> $p */
function a9(array $p): void { foreach ($p as $v) { if ($v) { $f = $v; break; } } if ($p) { echo $f; } }
/** @param list<int> $p */
function b1(array $p): void { foreach ($p as $v) { if ($v) { break; } $f = 1; } if ($p) { echo $f; } }
/** @param list<int> $p */
function b2(array $p): void { foreach ($p as $v) { if ($v) { $v = 'x'; break; } $f = 1; } if (!$p) { echo $v; } }
