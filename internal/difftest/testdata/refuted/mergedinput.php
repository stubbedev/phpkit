<?php

use Illuminate\Http\Request;

$given = [
    'plain' => 1,
    'nested.key' => 2,
    'scalar.below' => 3,
    '' => 4,
    '.' => 5,
    7 => 6,
    'list' => [1, 2],
    'none' => null,
    'object.below' => 7,
];
foreach ($given as $key => $value) {
    foreach ([[], ['scalar' => 'text'], ['nested' => ['key' => 1]], ['a', 'b']] as $held) {
        $request = Request::create('/', 'POST', $held);
        $request->merge([$key => $value]);
        $request->merge($given);
        if ($request->request->all() === []) {
            return false;
        }
    }
}

return (string) (new \ReflectionMethod(\Symfony\Component\HttpFoundation\ParameterBag::class, 'all'))->getReturnType() === 'array';
