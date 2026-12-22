<?php
namespace Rules\SetHooks;
class A {
 public int $a { set { } }
 public int $b { set { $this->b = $value; } }
 public int $c { set { if ($value > 1) { $this->c = $value; } } }
 public int $d { set => $value + 1; }
 public int $e { set { if ($value > 1) { return; } $this->e = $value; } }
 public int $f { set { if ($value > 1) { throw new \Exception(); } $this->f = $value; } }
 public int $g { get => $this->h; set { $this->h = 1; } }
 public int $h;
 public int $i { &get => $this->i; set { $this->i = $value; } }
 public array $j { &get { return $this->j; } set { $this->j = $value; } }
 public int $k { &get => $this->k; }
 private array $data = [];
 public array $l { &get { return $this->data; } set { $this->data = $value; } }
 public int $m { get => $this->m; set { $this->n($value); } }
 private function n(int $v): void {}
 public int $o { get => $this->o; set { $this->o += 1; } }
 public array $p { get => $this->p; set { $this->p[] = 1; } }
 public int $q { get => $this->q; set { while (true) { $this->q = 1; } } }
 public int $r { get => $this->r; set { foreach ([1] as $_) { $this->r = 1; } } }
 public int $s { get => $this->s; set { [$this->s] = [1]; } }
 public int $t { get => $this->t; set { try { $this->t = 1; } catch (\Exception $e) { } } }
 public int $u { get => $this->u; set { switch ($value) { case 1: $this->u = 1; break; default: $this->u = 2; } } }
 public int $w { get => $this->w; set { if ($value) { $this->w = 1; } else { exit; } } }
 public int $x { get => $this->x; set { $value && $this->x = 1; } }
 public int $y { get => $this->y; set { $f = function () { $this->y = 1; }; } }
 public int $z { get => $this->z; set { if ($value > 1) { $this->z = $value; return; } } }
}
class Parented {
 public int $a = 1;
 public int $b = 1;
 public array $c = [];
 private int $d = 1;
}
class Child extends Parented {
 public int $a { &get => $this->a; set { $this->a = $value; } }
 public int $b { &get => $this->b; }
 public array $c { &get { return $this->j; } set { $this->j = $value; } }
 public array $j = [];
 public int $d { &get => $this->d; set => $value; }
}
