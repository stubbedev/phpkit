<?php

namespace Asks;

final class Values
{
    private int $size = 1;

    public function joined($any) { return 'x' . $any; }
    public function appended($any) { $all = 'x'; $all .= $any; return $all; }
    public function cast($any) { return (string) $any; }
    public function compared($any) { return $any == 'x'; }
    public function item($any) { return $any['k']; }
    public function property($any) { return $any->size; }
    public function parts($any) { [$first] = $any; return $first; }
    public function returned($any): ?string { return $any; }
    public function same($any) { return $any === 'x'; }
    public function own() { return $this->size + 1; }
    public function whole($any) { return (int) $any; }
    public function unsets() { unset($this->size); }
}

final class Other
{
    public function unsets($other, $name) { unset($other->length, $other->$name); }
}
