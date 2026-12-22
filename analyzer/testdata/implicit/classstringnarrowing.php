<?php
namespace Classstringnarrowing;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @template T of int|string|\UnitEnum */
class Lx { private const RE = "/a\u{200D}/u"; private const RF = '/a'.self::RE.'/'; const RI = [1, 'a' => self::RE];
    /** @param T $t */
    public function lit(int|string|\UnitEnum $t): void { if ($t instanceof \UnitEnum) { show($t); show($t->name); show($t::cases()); } show(self::RE); show(self::RF); show(self::RI); }
}
class Hold { public string $typeName = ''; public string $o = '';
  public function f(self $self, string $c, array $rows, array $lines): void {
    $isB = is_subclass_of($self->typeName, \BackedEnum::class);
    $self->o = 'x';
    if ($isB && !$self->o) { show($self->typeName); show($self->typeName::cases()); }
    if (is_subclass_of($c, \BackedEnum::class)) { show($c); show($c::cases()); }
    $isC = is_subclass_of($c, \BackedEnum::class);
    if ($isC) { show($c); show($c::cases()); }
    try { echo 1; } catch (\Nope\Ex $e) { show($e); show($e->getMessage()); show($e->nope()); show($e->getPrevious()); }
    $u = [];
    foreach ($rows as $rk => $row) {
      foreach ($row as $col => $cell) {
        foreach (explode("\n", $cell) as $lk => $line) {
          if (0 === $lk) { $rows[$rk][$col] = $line; } else {
          if (!\array_key_exists($rk, $u) || !\array_key_exists($lk, $u[$rk])) { $u[$rk][$lk] = $this->copy($rows, $rk); }
          show($u); show($u[$rk][$lk]);
          $u[$rk][$lk][$col] = $line; show($u);
          }
        }
      }
    }
    show($u);
  }
  private function copy(array $rows, int $i): array { return []; }
  /** @param (callable($this): int)|int $n */
  public function un($n, \Closure|string $cs, callable|\Closure|null $cc): void { show($n($this)); show($n('a')); show($cs(1)); show($cc(1)); }
}
