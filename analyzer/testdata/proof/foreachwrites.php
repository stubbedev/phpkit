<?php
namespace ForeachWrites;
class Leaf { public int $v = 1; }
class Node { public int $n = 2; }
class Tree {
    /** @var list<Leaf> */
    public array $leaves = [];
    /** @var array<string, int> */
    private array $counts = ['a' => 1];
    public function direct(): void { foreach ($this->leaves as &$leaf) { $leaf = new Node(); } unset($leaf); }
    public function maybe(bool $b): void { foreach ($this->leaves as &$leaf) { if ($b) { $leaf = new Node(); } } unset($leaf); }
    public function str(): void { foreach ($this->counts as &$c) { $c = (string) $c; } unset($c); }
    public function keyed(): void { foreach ($this->leaves as $i => &$leaf) { $leaf = new Node(); } unset($leaf); }
    public function plain(): void { foreach ($this->leaves as $i => $leaf) { $this->leaves[$i] = new Node(); } }
    public function after(): void { $l = null; foreach ($this->leaves as &$leaf) { $l = 1; } $leaf = new Node(); }
    public function ok(): void { foreach ($this->leaves as &$leaf) { $leaf = new Leaf(); } unset($leaf); }
    public function okCount(): void { foreach ($this->counts as &$c) { $c++; } unset($c); }
    public function okRead(): int { $s = 0; foreach ($this->leaves as &$leaf) { $s += $leaf->v; } unset($leaf); return $s; }
    public function used(): int { $s = 0; foreach ($this->leaves as $leaf) { $s += $leaf->v; } return $s; }
    /** @var list<Leaf> */
    public static array $all = [];
    public static function stat(): void { foreach (self::$all as &$leaf) { $leaf = new Node(); } unset($leaf); }
    /** @var array<string, list<Leaf>> */
    public array $deep = [];
    public function nested(): void { foreach ($this->deep as &$list) { foreach ($list as &$leaf) { $leaf = new Node(); } unset($leaf); } unset($list); }
    public function appendsOther(): void { foreach ($this->deep as &$list) { $list[] = new Node(); } unset($list); }
    public function okAppend(): void { foreach ($this->deep as &$list) { $list[] = new Leaf(); } unset($list); }
}
/** @param list<Leaf> $l
 * @return list<Leaf> */
function local(array $l): array { foreach ($l as &$x) { $x = new Node(); } unset($x); return $l; }
