<?php
namespace Nestedplainarrays;
class K {
  /** @param array<string> $p */ public function s(array $p): void {}
  /** @param array<list<string>> $p */ public function ls(array $p): void {}
  /** @param array<array<string, int>> $p */ public function as(array $p): void {}
  /** @param array<non-empty-array<int>> $p */ public function ne(array $p): void {}
  /** @param array<array{a: int}> $p */ public function sh(array $p): void {}
  /** @param array<array{a?: int}> $p */ public function so(array $p): void {}
  /** @param array<callable> $p */ public function ca(array $p): void {}
  /** @param array<iterable<int>> $p */ public function it(array $p): void {}
  /** @param array<\Countable|array<int>> $p */ public function co(array $p): void {}
  /** @param array<object> $p */ public function ob(array $p): void {}
  /** @param array<array<array<int>>> $p */ public function aa(array $p): void {}
  /** @param array<list<mixed>> $p */ public function lm(array $p): void {}
  /** @param array<\Closure|string> $p */ public function cs(array $p): void {}
  /** @param array{list<string>, x?: string} $p */ public function sl(array $p): void {}
  /** @param mixed $m */
  public function a($m, $im, array $nat, iterable $it): void {
    foreach ([[$nat], [[$nat]], [$it], [$m], [$im]] as $z) {}
    $this->s([$nat]); $this->ls([$nat]); $this->as([$nat]); $this->ne([$nat]); $this->sh([$nat]); $this->so([$nat]);
    $this->ca([$nat]);
    $this->it([$nat]);
    $this->co([$nat]);
    $this->aa([$nat]);
    $this->lm([$nat]);
    $this->cs([$nat]);
    $this->sl([$nat]);
    $this->s([$it]);
    $this->ls([$it]);
    $this->as([$it]);
    $this->it([$it]);
    $this->co([$it]);
    $this->aa([[$nat]]);
    $this->aa([[$it]]);
    if (is_array($im)) {
      $this->ls([$im]);
      $this->sh([$im]);
      $this->aa([$im]);
    }
    $l = array_values($nat);
    $this->ls([$l]);
    $this->ca([$l]);
    $this->lm([$l]);
    $q = ['a' => $nat, 'b' => 'c'];
    $this->s($q); $this->cs($q);
  }
}
