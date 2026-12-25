<?php

namespace UnreadArguments;

use function strlen;

class Unread
{
    private object $own;

    public static function make(mixed $m): void { echo \Missing::make($m['a']); }
    public static function chained(mixed $m): void { echo \Missing::make($m['a'])->run($m['b']); }
    public static function ownless(mixed $m): void { echo $this->escape($m['a']); }
    public static function through(mixed $m): void { echo $this->own->escape($m['a']); }
    public static function offsets(): void { echo $this['a']['b']; }
    public static function created(mixed $m): void { echo new \Missing($m['a']); }
    public static function beside(mixed $m): void { echo $m['a'] . \Missing::make($m['b']); }
    public static function around(mixed $m): void { echo strlen(\Missing::make($m['a'])); }
    public function bound(mixed $m): void { $this->own->run($m['a']); }
    public function known(mixed $m): void { self::make($m['a']); }
}
