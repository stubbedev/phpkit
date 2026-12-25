<?php

use Symfony\Component\HttpFoundation\HeaderUtils;
use Symfony\Component\HttpFoundation\Request;

$held = static fn(array $values) => array_all($values, static fn(mixed $value): bool => is_string($value) || is_array($value));
foreach (['', 'a', 'a=1', 'a=', '=1', 'a[]=1&a[]=2', 'a[b][c]=1', 'a[=1', 'a.b=1&a_b=2', '1=1&2[3]=4', "a\0b=1", '%5B%5D=1', '&&', 'a=%00', '_=1', 'a_b[c_d]=1'] as $query) {
    parse_str($query, $parsed);
    if (!$held($parsed) || !$held(HeaderUtils::parseQuery($query))) {
        return false;
    }
}

final class PreparedRequest extends Request
{
    public function prepared(): string
    {
        return $this->prepareRequestUri();
    }
}

foreach (['', '?a=1', 'http://h?a=1', 'http://h/p?a=1#f', 'x', '//h?a', 'http:///bad?a=1', 'h:99999999?a=1', '?', "\0?a=1", 7, 1.5, true, null] as $uri) {
    $parts = @parse_url((string) $uri);
    if (isset($parts['query']) && !is_string($parts['path'] ?? '/')) {
        return false;
    }
    $request = new PreparedRequest(server: ['REQUEST_URI' => $uri]);
    if (is_string($uri)) {
        $request->prepared();
    }
}

return true;
