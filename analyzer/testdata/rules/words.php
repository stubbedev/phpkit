<?php

namespace Words;

function words(int $i, ?string $s, object $o): void
{
    $a = $o xor $i > 1;
    $b = ($o xor $i > 1);
    $c = ($i > 1 xor $o);
    $d = ($o and $i > 1);
    $e = ($i > 1 or $o);
    $f = (null xor $s);
    $g = ($i > 1 and $i < 0);
}
