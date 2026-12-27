<?php

namespace Zoo;

use Closure as Bound;
use Farm\Cow;

class Binding extends Animal
{
    public function bind(Cow $cow, Dog $dog, object $any, Phone $phone): void
    {
        $write = function (): void {
            $this->held = 'x';
        };
        Bound::bind($write, $cow, Cow::class)();
        \Closure::bind($write, $dog, '\Zoo\Dog')();
        $write->bindTo($cow, newScope: Cat::class)();
        $write->bindTo($this, parent::class)();
        $write->call($any);
        (fn() => $this->held = 'x')->call($dog);
        $phone->call($any);
    }
}
