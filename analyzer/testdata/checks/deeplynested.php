<?php

namespace DeeplyNested;

/** @param list<int> $xs */
function counted(int $n, array $xs): int|float
{
    $seen = null;
    $count = 0;
    $kind = 'first';
    $names = [];
    for ($a = 0; $a < $n; $a++) {
        for ($b = 0; $b < $n; $b++) {
            foreach ($xs as $c) {
                $d = 0;
                while ($d < $c) {
                    $d++;
                    $e = 0;
                    do {
                        $e++;
                        foreach ($xs as $f) {
                            for ($g = 0; $g < $f; $g++) {
                                $h = 0;
                                while ($h < $g) {
                                    $h++;
                                    if ($seen === null) {
                                        $count++;
                                    } elseif ($seen > $h) {
                                        $count--;
                                    }
                                    if ($kind === 'third') {
                                        return $count;
                                    }
                                    if ($kind === 'second') {
                                        $kind = 'third';
                                    }
                                    if ($count > 100 && isset($names['x'])) {
                                        break 3;
                                    }
                                    $seen = $h;
                                }
                                $names['x'] = $h;
                            }
                        }
                    } while ($e < $d);
                }
                if ($count > 5) {
                    $kind = 'second';
                }
            }
        }
        if ($seen !== null) {
            $count += $seen;
        }
    }

    return $seen === null ? 0 : $count;
}

/** @param list<int> $xs */
function wrong(int $n, array $xs): int|float
{
    $total = 0;
    foreach ($xs as $a) {
        foreach ($xs as $b) {
            foreach ($xs as $c) {
                foreach ($xs as $d) {
                    foreach ($xs as $e) {
                        foreach ($xs as $f) {
                            foreach ($xs as $g) {
                                foreach ($xs as $h) {
                                    $total += $h;
                                    if (is_int($total)) {
                                        $total += strlen($n);
                                    }
                                    $last = $h;
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    return $total + $last;
}

function cleanedUp(string $path): string
{
    $state = 'open';
    $tries = 0;
    try {
        $state = \file_get_contents($path);
    } finally {
        try {
            $tries++;
        } finally {
            try {
                $tries++;
            } finally {
                try {
                    $tries++;
                } finally {
                    try {
                        $tries++;
                    } finally {
                        try {
                            $tries++;
                        } finally {
                            try {
                                $tries++;
                            } finally {
                                try {
                                    $tries++;
                                } finally {
                                    try {
                                        $tries++;
                                    } finally {
                                        $tries++;
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    return $state === false ? (string) $tries : $state;
}

/** @param list<int> $xs */
function collected(array $xs): int|float
{
    $sum = 0;
    $most = null;
    $outer = function () use ($xs, &$sum, &$most) {
        foreach ($xs as $x) {
            (function () use ($xs, $x, &$sum, &$most) {
                foreach ($xs as $y) {
                    (function () use ($xs, $x, $y, &$sum, &$most) {
                        foreach ($xs as $z) {
                            (function () use ($x, $y, $z, &$sum, &$most) {
                                $sum += $x * $y * $z;
                                if ($most === null || $most < $sum) {
                                    $most = $sum;
                                }
                            })();
                        }
                    })();
                }
            })();
        }
    };
    $outer();

    return $most === null ? 0 : $most;
}
