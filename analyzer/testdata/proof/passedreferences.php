<?php
namespace PassedReferences;

interface Keeper { public function keep(int &$v): void; public function spoil(): void; }
final class Impl implements Keeper {
    private mixed $r = null;
    public function keep(int &$v): void { $this->r = &$v; }
    public function spoil(): void { $this->r = 'x'; }
}
abstract class Base { abstract public function keep(int &$v): void; abstract public function spoil(): void; }
final class Sub extends Base {
    private mixed $r = null;
    public function keep(int &$v): void { $this->r = &$v; }
    public function spoil(): void { $this->r = 'x'; }
}
class Plain { public function keep(int &$v): void { $v = 1; } public function spoil(): void {} }
final class Override extends Plain {
    private mixed $r = null;
    public function keep(int &$v): void { $this->r = &$v; }
    public function spoil(): void { $this->r = 'x'; }
}

function byInterface(Keeper $k): int { $a = 1; $k->keep($a); $k->spoil(); return $a; }
function byAbstract(Base $k): int { $a = 1; $k->keep($a); $k->spoil(); return $a; }
function byOverride(Plain $k): int { $a = 1; $k->keep($a); $k->spoil(); return $a; }

/** @param \Closure(int): void $spoil */
function byCallable(callable $keep, \Closure $spoil): int { $a = 1; $keep($a); $spoil(1); return $a; }

final class Holder {
    private mixed $r = null;
    /** @var array<mixed> */
    private array $all = [];
    public int $n = 1;
    /** @var array<int, int> */
    public array $items = [1, 2];
    public function keep(int &$v): void { $this->r = &$v; }
    public function spoil(): void { $this->r = 'x'; }
    public function onward(int &$v): void { $this->keep($v); }
    public function onwardItem(int &$v): void { $all = [&$v]; $this->all = $all; }
    public function spoilItem(): void { $this->all[0] = 'x'; }
    public function onwardStatic(int &$v): void { Statics::keep($v); }
}
final class Statics {
    private static mixed $r = null;
    public static function keep(int &$v): void { self::$r = &$v; }
    public static function spoil(): void { self::$r = 'x'; }
}

function arrayItem(Holder $k): int { $a = [1, 2]; $k->keep($a[0]); $k->spoil(); return $a[0]; }
function onward(Holder $k): int { $a = 1; $k->onward($a); $k->spoil(); return $a; }
function onwardItem(Holder $k): int { $a = 1; $k->onwardItem($a); $k->spoilItem(); return $a; }
function onwardStatic(Holder $k): int { $a = 1; $k->onwardStatic($a); Statics::spoil(); return $a; }
final class Prop {
    /** @var mixed */
    public $n = 1;
    public function own(Holder $k): int { $this->n = 1; $k->keep($this->n); $k->spoil(); return $this->n; }
}
/** @return \Closure(): void */
function pushes(array &$values): \Closure { return function () use (&$values): void { $values[0] = 'x'; }; }
function itemWritten(): int { $a = [1]; $f = pushes($a); $f(); return $a[0]; }
/** @return \Closure(): void */
function appends(array &$values): \Closure { return function () use (&$values): void { $values[] = 'x'; }; }
function itemAppended(): int { $a = [1]; $f = appends($a); $f(); $s = 0; foreach ($a as $v) { $s = twice($v); } return $s; }
function twice(int $n): int { return $n * 2; }
/** @return \Closure(): void */
function sorter(array &$values): \Closure { return function () use (&$values): void { spoilArray($values); }; }
function spoilArray(array &$v): void { $v = ['x']; }
function passedOnInClosure(): int { $a = [1]; $f = sorter($a); $f(); return $a[0]; }

function keepsStatic(int &$v): void { static $kept; $kept = &$v; }
/** @return array<mixed> */
function &store(): array { static $all = []; return $all; }
function keepGlobal(int &$v): void { $GLOBALS['kept'] = [&$v]; }
function spoilGlobal(): void { $GLOBALS['kept'][0] = 'x'; }
function globalKept(): int { $a = 1; keepGlobal($a); spoilGlobal(); return $a; }

function boundParam(\mysqli_stmt $s): int { $a = 1; $s->bind_result($a); $s->fetch(); return $a; }
function pdoParam(\PDO $p): int { $id = 0; $s = $p->query('select \'x\' as id'); if ($s === false) { return 0; } $s->bindColumn('id', $id); $s->fetch(\PDO::FETCH_BOUND); return $id; }

function keepObject(int &$v): object { $o = new \stdClass(); $o->r = &$v; return $o; }
function objectKept(): int { $a = 1; $o = keepObject($a); $o->r = 'x'; return $a; }
/** @return \Generator<int, int> */
function gen(int &$v): \Generator { yield 1; $v = 'x'; yield 2; }
function generatorKeeps(): int { $a = 1; foreach (gen($a) as $_) { } return $a; }
/** @return \Generator<int, int> */
function genMixed(mixed &$v): \Generator { yield 1; $v = 'x'; yield 2; }
function generatorLater(): int { $a = 1; $g = genMixed($a); $a = 1; foreach ($g as $_) { } return $a; }
function arrowKept(): int { $a = 1; $b = [&$a]; $f = fn () => array_walk($b, function (&$v): void { $v = 'x'; }); $f(); return $a; }
