<?php

namespace Inspect\SpentClosures;

/** @return list<array{int|string, int|string}> */
function givenDeepInside(int $n): array
{
    $seen = [];
    $x = $y = $z = 0;
    for ($p = 0; $p < $n; $p++) {
        for ($q = 0; $q < $n; $q++) {
            for ($r = 0; $r < $n; $r++) {
                for ($s = 0; $s < $n; $s++) {
                    for ($t = 0; $t < $n; $t++) {
                        for ($u = 0; $u < $n; $u++) {
                            for ($v = 0; $v < $n; $v++) {
                                $seen[$p] = (function () use ($x): array {
                                    $left = 0;
                                    $give = function ($given) use (&$left) {
                                        $left = $given;

                                        return $given;
                                    };
                                    $gave = $give($x);

                                    return [$gave, $left];
                                })();
                            }
                        }
                    }
                }
            }
        }
        $x = $y;
        $y = $z;
        $z = 'new';
    }

    return array_values($seen);
}

/** @return list<array{int|string, int|string}> */
function givenDeepInsideThroughout(): array
{
    return givenDeepInside(4);
}
