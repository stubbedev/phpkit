<?php
namespace Checks\AttributedProperties;
#[\Attribute]
class At {}
class T {
  #[At]
  public Missing $a;
  #[At]
  private int $u;
  #[At]
  public $nt;
  #[At]
  public array $arr;
  #[At]
  public int $def = 'x';
  public
    int
    $x = 'x';
  private
    $y;
  public int $p1 = 1,
    $p2 = 'x',
    $p3;
  public function __construct(
    #[At]
    private Missing $prom,
    #[At]
    private int $unread,
    #[At]
    public array $arr2,
  ) {}
  #[At]
  public function m($q) {}
}
