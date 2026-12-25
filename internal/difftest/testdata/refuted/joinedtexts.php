<?php

use Symfony\Component\HttpFoundation\Session\Storage\Handler\PdoSessionHandler;

$text = new class() {
    public function __toString(): string
    {
        return 'text';
    }
};
foreach ([null, false, true, 0, 1.5, NAN, '', 'x', [], [[1]], $text, new SplFileInfo('a'), new stdClass(), static fn (): int => 1, fopen('php://memory', 'r')] as $value) {
    try {
        if (!is_string(@('x'.$value))) {
            return false;
        }
    } catch (Error $error) {
        if (!str_contains($error->getMessage(), 'could not be converted to string')) {
            return false;
        }
    }
}

$build = new ReflectionMethod(PdoSessionHandler::class, 'buildDsnFromUrl');
$handler = (new ReflectionClass(PdoSessionHandler::class))->newInstanceWithoutConstructor();

return @$build->invoke($handler, 'mysql://localhost/db?charset=utf8&unix_socket=s') === 'mysql:charset=utf8;unix_socket=s;dbname=db;'
    && str_starts_with(@$build->invoke($handler, 'mysql://localhost/db?charset[]=utf8&unix_socket[]=s'), 'mysql:charset=Array;unix_socket=Array;');
