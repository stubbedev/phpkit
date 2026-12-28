<?php
namespace Agreed\Intersectedtemplates;
interface Named { public function name(): string; }
abstract class Type {}
class Obj extends Type implements Named { public function name(): string { return 'o'; } }
class Iface extends Type implements Named { public function name(): string { return 'i'; } }
class Bare extends Type {}
class Extender {
    /**
     * @template T of Type
     * @param T&Named $type
     * @return T&Named
     */
    public function named(Type $type): Type { return $type; }
    /**
     * @template T of Type
     * @param (T&Named)|null $type
     * @return T|null
     */
    public function maybe(?Type $type): ?Type { return $type; }
    /** @param array<string, Type&Named> $all */
    public function all(array $all, ?Obj $o, Iface $i, Bare $b): Obj {
        foreach ($all as $each) { \Agreed\shown($this->named($each)); }
        \Agreed\shown($this->maybe($o));
        \Agreed\shown($this->named($i));
        $this->named($b);
        return $this->named($i);
    }
    public function kept(Obj $o): Obj { return $this->named($o); }
}
