<?php
namespace Strict\Clonedproperties;

interface A {}
interface B extends A { public function only(): int; }
class Cloned
{
    public function __construct(private readonly A $a)
    {
        if (!$this->a instanceof B) {
            throw new \Exception();
        }
    }

    public function f(): int
    {
        return $this->a->only();
    }

    public function __clone()
    {
        $this->a = new class implements A {};
    }
}
