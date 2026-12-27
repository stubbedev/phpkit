<?php

namespace Zoo;

class OwnBinding
{
    private string $held = 'a';

    public function bind(self $other): void
    {
        $write = function (): void {
            $this->held = 'x';
        };
        \Closure::bind($write, $other)();
        \Closure::bind($write, $other, self::class)();
        \Closure::bind($write, $other, OwnBinding::class)();
        \Closure::bind($write, $other, 'static')();
        \Closure::bind($write, $other, 'Zoo\OwnBinding')();
        $write->bindTo($other, __CLASS__)();
        $write->bindTo($other, $this)();
        $write->bindTo($other, static::class)();
        $write->call($this);
    }

    public function held(): string
    {
        return $this->held;
    }
}
