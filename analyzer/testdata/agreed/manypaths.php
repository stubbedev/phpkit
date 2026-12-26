<?php
namespace Agreed\Manypaths;
class S { public ?string $v = null; public int $o = 0; public ?S $next = null;
 public int $a = 0; public int $b = 0; public int $c = 0; public int $d = 0; public int $e = 0; public int $f = 0; public int $g = 0; public int $h = 0; public int $i = 0; public int $j = 0; public int $k = 0; public int $l = 0; public int $m = 0; public int $n = 0; public int $p = 0; public int $q = 0; public int $r = 0;
 function w(): ?string { return $this->v; }
 function own(): void { $this->a = 1; $this->b = 1; $this->c = 1; $this->d = 1; $this->e = 1; $this->f = 1; $this->g = 1; $this->h = 1; $this->i = 1; $this->j = 1; $this->k = 1; $this->l = 1; $this->m = 1; $this->n = 1; $this->p = 1; $this->q = 1; $this->r = 1;
  if ($this->w() === 'on') { \Agreed\shown($this->w()); $this->o = 1; \Agreed\shown($this->w()); \Agreed\shown($this->a); } }
 function other(S $x): void { $x->a = 1; $x->b = 1; $x->c = 1; $x->d = 1; $x->e = 1; $x->f = 1; $x->g = 1; $x->h = 1; $x->i = 1; $x->j = 1; $x->k = 1; $x->l = 1; $x->m = 1; $x->n = 1; $x->p = 1; $x->q = 1; $x->r = 1;
  if ($x->w() === 'on') { $x->o = 1; \Agreed\shown($x->w()); \Agreed\shown($x->a); } }
 function deep(S $x): void { $x->a = 1; $x->b = 1; $x->c = 1; $x->d = 1; $x->e = 1; $x->f = 1; $x->g = 1; $x->h = 1; $x->i = 1; $x->j = 1; $x->k = 1; $x->l = 1; $x->m = 1; $x->n = 1; $x->p = 1; $x->q = 1; $x->r = 1;
  if ($x->next?->next?->next?->next?->next !== null && $x->next->next->next->next->next->w() === 'on') { \Agreed\shown($x->next->next->next->next->next->w()); $x->next->next->next->next->next->o = 1; \Agreed\shown($x->next->next->next->next->next->w()); } }
 function linked(): void { $this->a = 1; $this->b = 1; $this->c = 1; $this->d = 1; $this->e = 1; $this->f = 1; $this->g = 1; $this->h = 1; $this->i = 1; $this->j = 1; $this->k = 1; $this->l = 1; $this->m = 1; $this->n = 1; $this->p = 1; $this->q = 1; $this->r = 1;
  $on = $this->w() === 'on'; if ($on) { \Agreed\shown($this->w()); } $this->o = 1; if ($on) { \Agreed\shown($this->w()); } }
 function copied(): void { $this->a = 1; $this->b = 1; $this->c = 1; $this->d = 1; $this->e = 1; $this->f = 1; $this->g = 1; $this->h = 1; $this->i = 1; $this->j = 1; $this->k = 1; $this->l = 1; $this->m = 1; $this->n = 1; $this->p = 1; $this->q = 1; $this->r = 1;
  $w = $this->w(); $this->o = 1; if ($w === 'on') { \Agreed\shown($w); \Agreed\shown($this->w()); } }
}
