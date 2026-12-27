<?php
namespace ImplicitWrites\Weak;
final class B {
    public int $n = 0; public string $s = '';
    public function __toString(): string { $this->n++; return 'b'; }
}
final class Pure implements \Countable { public int $n = 0;
    /** @var array<string, int> */ private array $d = [];
    private int $w = 0;
    public int $twice { get => $this->n * 2; }
    public int $noted { get { $this->w++; return 1; } }
    public function __toString(): string { return 'b' . $this->n; }
    public function __get(string $k): int { return $this->d[$k] ?? 0; }
    public function count(): int { return $this->n; }
    public function __invoke(): int { return $this->n; }
}
final class T { public string $s = ''; public B $b; public function __construct(string $x) {} }
function takes(string $s): int { return 1; }
function show(bool $b, string $w): void { echo $w, ' ', var_export($b, true), "\n"; }
function kept(Pure $p): void {
    $p->n = 1; $q = "$p"; show($p->n === 1, 'KEPT string');
    $p->n = 1; $q = $p->zz; show($p->n === 1, 'KEPT get');
    $p->n = 1; $q = count($p); show($p->n === 1, 'KEPT count');
    $p->n = 1; $q = $p(); show($p->n === 1, 'KEPT invoke');
    $p->n = 1; $q = $p->twice; show($p->n === 1, 'KEPT hook');
    $p->n = 1; $q = $p->noted; show($p->n === 1, 'lost hook');
}
function loops(B $b, T $t): void {
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop echo'); echo $b; }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop concat'); $q = 'a' . $b; }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop property'); $t->s = $b; }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop argument'); $q = takes($b); }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop builtin argument'); $q = strlen($b); }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop new'); $q = new T($b); }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop in_array'); $q = in_array('q', [$b]); }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop implode'); $q = implode('q', [$b]); }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop compare'); $q = $b == 'c'; }
    $b->n = 1; for ($i = 0; $i < 2; $i++) { show($b->n === 1, 'loop switch'); switch ($b) { case 'c': break; } }
    $b->n = 1; $q = array_unique([$b, $b]); show($b->n === 1, 'array_unique');
    $b->n = 1; $a = [$b, 'a']; sort($a); show($b->n === 1, 'sort');
    $b->n = 1; $q = array_keys([$b, 'a'], 'b'); show($b->n === 1, 'array_keys');
    $b->n = 1; $q = str_replace('a', 'b', $b); show($b->n === 1, 'str_replace');
    $b->n = 1; $q = str_replace('a', 'b', [$b]); show($b->n === 1, 'str_replace items');
    $b->n = 1; $q = array_combine([$b], [1]); show($b->n === 1, 'array_combine');
    $b->n = 1; $q = array_fill_keys([$b], 1); show($b->n === 1, 'array_fill_keys');
    $b->n = 1; $q = array_diff([$b], ['a']); show($b->n === 1, 'array_diff');
    $b->n = 1; $q = max($b, 'a'); show($b->n === 1, 'max');
    $b->n = 1; $q = [$b] == ['a']; show($b->n === 1, 'array ==');
    $b->n = 1; $q = $b ? 1 : 2; show($b->n === 1, 'KEPT truth');
}
