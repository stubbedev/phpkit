<?php
namespace Implicit\Casepaths;
/** @return mixed */
function read() { return ['a', 1]; }
function kind(): object {
    $r = read();
    switch ($r[0]) {
        case 'a':
        case 'b':
            echo 1;
        case 'c':
            return (object) ['kind' => $r[0], 'x' => $r[1]];
        default:
            throw new \Exception($r[0]);
    }
}
function other(): object {
    $r = read();
    switch ($r[0]) {
        case 'a':
            $r = read();
            return (object) ['kind' => $r[0]];
        default:
            return (object) ['kind' => $r[2]];
    }
}
