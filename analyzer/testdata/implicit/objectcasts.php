<?php

namespace App\ObjectCasts;

/** @param array<string, int> $map
 * @param object{name: string} $shape */
function objectCasts(array $map, object $shape): void
{
    $cast = (object) ['mark' => 0, 'text' => 'a'];
    \strlen($cast->mark);
    \strlen($cast->text);
    \strlen(((object) $map)->mark);
    \abs($shape->name);
}
