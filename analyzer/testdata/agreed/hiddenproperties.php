<?php
namespace Agreed\Hiddenproperties;
/** @property ?string $name
 *  @property ?string $prot
 *  @property ?string $pub */
class H {
    private string $name = 'n';
    protected string $prot = 'p';
    public string $pub = 'q';
    public ?array $a = null;
    public function &__get(string $n): mixed { $v = 'magic ' . $n; $r = $n === 'name' ? null : $v; return $r; }
    public function __set(string $n, mixed $v): void { echo "set $n\n"; }
    public function own(): string { \Agreed\shown($this->name); return $this->name ?? 'x'; }
}
class K extends H {
    public function kid(): void { \Agreed\shown($this->name); \Agreed\shown($this->prot); }
}
/** @property-read int $x */
class NoGet { private string $x = ''; }
function f(H $h, K $k): void {
    \Agreed\shown($h->name); \Agreed\shown($h->prot); \Agreed\shown($h->pub);
    \Agreed\shown($k->name);
    echo $h->name ?? 'def'; echo $h->pub ?? 'def';
    $h->name = null; $h->prot = null; $h->pub = null; $h->name = 5;
}
function g(NoGet $n): void { \Agreed\shown($n->x); echo $n->x; }
