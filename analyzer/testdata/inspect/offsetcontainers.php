<?php

namespace App\OffsetContainers;

/**
 * @param array{int, string, int}|string $token
 * @param array{int}|null $maybe
 */
function comparedOffsets(array|string $token, ?array $maybe): void
{
    if ($token[0] === 5) {
        echo \count($token);
    }
    if (\is_int($token[0])) {
        echo \count($token);
    }
    if ($maybe[0] !== null) {
        echo \count($maybe);
    }
    if ($maybe[0] === null) {
        echo \is_array($maybe);
    }
}

function tokens(string $code, int $i): void
{
    $tokens = \token_get_all($code);
    if (isset($tokens[$i + 1]) && $tokens[$i + 1][0] === \T_WHITESPACE) {
        $tokens[$i + 1][1] = 'x' . $tokens[$i + 1][1];
        $tokens[$i + 1][2]--;
    }
}
