<?php
namespace Promoteddefaults;
class A {
  function __construct(
    /** @var positive-int */ public int $a = 0,
    /** @var int */ public array $b = [],
    /** @var int */ public array $c,
    /** @var list<string> */ public array $e = [1],
  ) {}
}
class B {
  /** 
   * @param positive-int $a
   * @param int $b
   * @param int $c
   */
  function __construct(
    public int $a = 0,
    public array $b = [],
    public array $c,
  ) {}
}
