<?php

use function Symfony\Component\String\u;

preg_match_all('/\X/u', "e\u{301}a \u{1F468}\u{200D}\u{1F469}\n", $tail);
if (count($tail) !== 1 || count($tail[0]) !== 5 || array_filter($tail[0], is_string(...)) !== $tail[0]) {
    return false;
}
preg_match_all('/\X/u', '', $none);
if ($none !== [[]]) {
    return false;
}

return (string) u("ae\u{301}e\u{301}")->trimEnd("e\u{301}") === 'a'
    && (string) u("a\u{e9}zz")->trimEnd("\u{e9}..\u{ea}z") === 'a'
    && (string) u("a\u{1F468}\u{200D}\u{1F469}")->trimEnd("\u{1F468}\u{200D}\u{1F469}") === 'a'
    && (string) u('')->trimEnd("e\u{301}") === '';
