<?php

use Symfony\Component\HttpFoundation\Request;

$prepare = new ReflectionMethod(Request::class, 'prepareRequestUri');
$given = [null, false, true, 0, 7, 1.5, '', '/', '/a?b=c', 'a?b=c', '?b=c', 'http://h?b=c', 'http://h/a?b=c', 'http:///?b=c', [], ['/'], new ArrayObject(['/'])];

foreach ($given as $uri) {
    $request = new Request();
    $request->server->set('REQUEST_URI', $uri);
    try {
        $prepared = @$prepare->invoke($request);
    } catch (Error $error) {
        if (str_contains($error->getMessage(), 'Unsupported operand types') || !$error instanceof TypeError && !str_contains($error->getMessage(), 'Cannot use object')) {
            return false;
        }
        continue;
    }
    if (is_string($uri) && str_contains($uri, '?b=c') && !str_ends_with($prepared, '?b=c')) {
        return false;
    }
}

return true;
