<?php
namespace Agreed\Traitparents;
abstract class Rank { public function x(): int { return 1; } }
trait Named {
    private ?self $me = null;
    private ?parent $real = null;
    /** @var parent|null */
    private $told = null;
    public function me(self $a): self { \Agreed\shown($a); return $a; }
    public function up(parent $a): parent { \Agreed\shown($a); return $a; }
    public function meet(): ?self { \Agreed\shown($this->me); return $this->me; }
    public function upper(): ?parent { \Agreed\shown($this->real); \Agreed\shown($this->told); return $this->real; }
    /** @param parent $b
     * @return parent */
    public function told($b): object { \Agreed\shown($b); /** @var parent $c */ $c = make(); \Agreed\shown($c); $f = fn(parent $p): parent => $p; \Agreed\shown($f($b)); return $b; }
    public function store(object $o): void { if ($o instanceof parent) { \Agreed\shown($o); $this->real = $o; \Agreed\shown($this->real); $this->told = $o; } if ($o instanceof self) { \Agreed\shown($o); $this->me = $o; \Agreed\shown($this->me); } }
    public static function made(): ?parent { return null; }
}
function make(): object { return new \stdClass; }
class First extends Rank { use Named;
    public function all(First $f): void { \Agreed\shown($this->me($f)); \Agreed\shown($this->up($f)); \Agreed\shown($this->told($f)); \Agreed\shown($this->real); \Agreed\shown($this->told); \Agreed\shown($this->me); \Agreed\shown($f->meet()); \Agreed\shown($f->upper()); \Agreed\shown(self::made()); $this->up($f)->x(); $this->up($f)->nope(); $this->up(new \stdClass); }
}
class Base2 extends Rank { public function y(): int { return 2; } }
class Second extends Base2 { use Named; public function all(Second $f): void { $this->up($f)->y(); \Agreed\shown($this->up($f)); $this->up(new First); } }
trait Outer { use Named; public function out(): ?parent { return $this->upper(); } }
class Third extends Base2 { use Outer; public function all(Third $f): void { \Agreed\shown($f->up($f)); \Agreed\shown($f->out()); \Agreed\shown($f->upper()); } }
