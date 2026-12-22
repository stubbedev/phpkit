<?php
namespace Agreed\Staticgenerics;
/** @template TM of Model */
class Coll { /** @param TM $m */ function __construct($m) {} }
/** @template TM of Model */
class Bld { /** @return Coll<TM> */ function get(): Coll { throw new \Exception; } /** @return static */ function wh() { return $this; } /** @return TM */ function first() { throw new \Exception; } }
class Model {
  /** @return static */ public function ni() { return $this; }
  /** @return $this */ public function me() { return $this; }
  public function se(): static { return $this; }
  public function sf(): self { return $this; }
  /** @return Bld<static> */ public function q(): Bld { throw new \Exception; }
  /** @return Coll<static> */ public static function all(): Coll { throw new \Exception; }
  /** @return array<int, static> */ public function arr(): array { return [$this]; }
  /** @var ?static */ public $par;
}
/** @template T of Model
 * @template P of string */
class Rel {
  /** @var T */ public Model $r;
  /** @var Bld<T> */ public Bld $b;
  /** @param T $x
   * @param T&object{pivot: Model} $y
   * @param class-string<T> $c
   * @return T */
  function a(Model $x, $y, string $c): Model {
    
    
    
    if (rand()) { return $x->ni(); }
    if (rand()) { return $this->r->me(); }
    if (rand()) { return $x->sf(); }
    return $x->se();
  }
}
