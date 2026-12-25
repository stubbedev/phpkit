<?php
namespace Agreed\Declaredvalues;
class Nullish { /** @var null */ public $rows; /** @param null $n */ public function given($n): void {}
 public function store(?int $n, int $i): void { $this->rows = $n; $this->given($n); $this->rows = $i; $this->given($i); $this->rows = null; } }
class Unknowns { /** @var MissingClass::MODE */ public $mode = 1; /** @var list<int> */ public array $list = ['a']; /** @var array<string, int> */ public array $map = ['a' => 1, 'b' => 'x']; }
/** @param array<int, string> $a */ function keys(array $a, bool $b): int { foreach ($a as $k => $v) { if ($b) { break; } } return isset($k) ? ++$k : 0; }
/** @param array<string> $a */ function anyKeys(array $a): mixed { $k = 0; foreach ($a as $k => $v) { echo $v; } ++$k; $j = array_key_first($a); return --$k; }
class Definition { public function name(): ?string { return null; } }
function named(Definition $d): void { $class = $d->name(); foreach ($class::provided() as $v) { echo gettype($v); } }
/** @param array<array<mixed>> $methods */ function invoked(object $o, array $methods): void { foreach ($methods as $m => $args) { call_user_func_array([$o, $m], $args); } }
class Extensions { /** @return array<mixed> */ public static function all(): array { return func_get_args(); } public function f(): int { /** @var array<never> $args */ $args = self::all(); return count($args); } }
