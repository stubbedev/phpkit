<?php

class Binds
{
    public function bind(object $other)
    {
        $change = function (array $values) {
            $this->written = 1;
            $this->offset['a'][] = 2;
            self::$static = 3;
            [$this->taken, 'k' => $this->keyed] = $values;
            sort($this->passed);
            unset($this->removed);
            $this->called()->chained();
            self::named();
            $read = $this->read;
            $nested = fn() => $this->nested();
        };

        return $change->bindTo($other, $other);
    }

    public function plain()
    {
        $this->unmoved = 1;
    }
}

$outside = static function (Binds $binds) {
    $binds->outside = 1;
};
