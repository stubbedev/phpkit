<?php

namespace App\AliasClasses;

/** @phpstan-type Row array{id: int}
 * @phpstan-type Bad array{x: Missing}
 * @phpstan-type Loose array */
class Own {
  /** @var Row */ public array $r = ['id' => 1];
  /** @var Bad */ public array $b = [];
  /** @var Loose */ public array $l = [];
  /** @param Row $a
   * @return Row */
  public function m(array $a): array { return ['id' => 'a']; }
  /** @param Bad $a */ public function bad($a): void {}
  /** @param list<Loose> $a */ public function lo($a): void {}
}
