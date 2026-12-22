<?php
namespace Checks\UnknownLambdaClasses;
class T {
  public
    Missing $a;
  /** @var MissingDoc */
  public $b;
  /** @var int */
  public ?MissingTwo
    $c;
  public function m(): void {
    $f = function (NoParam $p): NoRet { throw new \Exception; };
    $g = fn (): NoArrow => throw new \Exception;
    $h = fn (): ?NoArrow => null;
    $i = static function (): NoA|NoB { throw new \Exception; };
    /** @return NoDoc */
    $j = function () { return 1; };
    /** @param NoDocP $x */
    $l = function ($x) { return 1; };
    echo gettype([$f, $g, $h, $i, $j, $l]);
  }
}
