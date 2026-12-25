<?php

use GuzzleHttp\UriTemplate\UriTemplate;

$text = new class() {
    public function __toString(): string
    {
        return 'text';
    }
};

foreach ([null, false, true, 0, 1.5, NAN, 'x', [], [[1]], $text, fopen('php://memory', 'r')] as $value) {
    if (!is_string(@(string) $value)) {
        return false;
    }
}

return UriTemplate::expand('{keys}', ['keys' => ['a' => 1, 'b' => 1.5, 'c' => true, 'd' => 'x', 'e' => $text]]) === 'a,1,b,1.5,c,1,d,x,e,text';
