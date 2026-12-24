<?php

$top = ['a' => 1, 'b' => 2];
\Illuminate\Support\Arr::forget($top, 'a');
$nested = ['a' => ['b' => ['c' => 1, 'd' => 2]], 'e' => 3];
\Illuminate\Support\Arr::forget($nested, ['a.b.c', 'e']);

return $top === ['b' => 2] && $nested === ['a' => ['b' => ['d' => 2]]];
