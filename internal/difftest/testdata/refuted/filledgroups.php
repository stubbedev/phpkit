<?php

use Brick\Math\BigNumber;
use GuzzleHttp\ProxyOptions;

$rational = (new ReflectionClassConstant(BigNumber::class, 'PARSE_REGEXP_RATIONAL'))->getValue();
foreach (['1/2', '-10/03', '+0/1'] as $number) {
    if (preg_match($rational, $number, $matches, PREG_UNMATCHED_AS_NULL) !== 1 || $matches['numerator'] === null || $matches['denominator'] === null) {
        return false;
    }
}
if (!str_contains($rational, '(?<numerator>[0-9]++)\/(?<denominator>[0-9]++)\z')) {
    return false;
}
foreach (['', ',', 'bold'] as $options) {
    preg_match_all('([^,;]+)', $options, $found);
    if (!is_array(array_shift($found))) {
        return false;
    }
}
preg_match('{^$}', '', $host);

return $host === [''] && explode(':', ':', 2) === ['', ''] && ProxyOptions::proxyScheme('http://[::1]:') === 'http';
