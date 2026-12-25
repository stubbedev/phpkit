<?php

use Illuminate\Support\Str;

$popped = (new ReflectionFunction('array_pop'))->getParameters()[0];
if (!$popped->isPassedByReference() || (string) $popped->getType() !== 'array') {
    return false;
}
foreach (['', 'a', 'VerifiedHuman', 'æbleTræ', ' two  words ', '1 2'] as $text) {
    foreach (['/\s+/u', '/(.)(?=[A-Z])/u'] as $pattern) {
        foreach ([0, PREG_SPLIT_NO_EMPTY, PREG_SPLIT_DELIM_CAPTURE] as $flags) {
            foreach (preg_split($pattern, $text, -1, $flags) as $part) {
                if (!is_string($part)) {
                    return false;
                }
            }
        }
    }
    if (!is_string(Str::pluralStudly($text)) || !is_string(Str::initials($text))) {
        return false;
    }
}
foreach ([Str::pluralStudly(...), Str::initials(...)] as $split) {
    try {
        $split("\xff");

        return false;
    } catch (TypeError) {
    }
}

return true;
