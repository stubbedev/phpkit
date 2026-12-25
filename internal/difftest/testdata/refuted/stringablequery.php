<?php

use GuzzleHttp\Psr7\Query;

$loose = new class() {
    public function __toString()
    {
        return 12;
    }
};
$typed = new class() {
    public function __toString(): string
    {
        return 'a b';
    }
};

return (string) (new ReflectionMethod($loose, '__toString'))->getReturnType() === 'string'
    && $loose->__toString() === '12'
    && Query::build(['n' => $loose, 't' => $typed]) === 'n=12&t=a%20b';
