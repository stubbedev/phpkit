<?php
namespace App\CallableKeys;
class Open { public static function stat(): void {} public function inst(): void {} }
final class Closed { public static function stat(): void {} }
function local(): void {}
/** @param array<callable-string, int> $a */
function reads(array $a): void {
    echo $a['strlen'];
    echo $a['STRLEN'];
    echo $a['\strlen'];
    echo $a['nope_fn'];
    echo $a[''];
    echo $a['App\CallableKeys\local'];
    echo $a['App\CallableKeys\Open::stat'];
    echo $a['App\CallableKeys\Open::inst'];
    echo $a['App\CallableKeys\Open::missing'];
    echo $a['App\CallableKeys\Closed::missing'];
    echo $a['Unknown\Cls::x'];
    echo $a['1abc::x'];
    echo $a['a b'];
}
/** @param array<callable-string&lowercase-string, int> $a */
function both(array $a): void
{
    echo $a['STRLEN'];
    echo $a['strlen'];
}
