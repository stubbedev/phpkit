<?php
// Reads the names of functions of PHP, each with the place of an argument and values for it, and
// lists those where every call with such a value throws an Error, whatever else is passed. Some
// call with another value has to return. A process of its own asks each, as calls may end it.
declare(strict_types=1);

require __DIR__ . '/asking.php';

const CALLS = 400;

/** Tells whether a call throws an Error. Anything else that is thrown is no refusal. */
function refuses(ReflectionFunction $f, array $choices, int $at, array $values): bool {
    $args = [];
    foreach (array_slice($choices, 0, mt_rand(max($at + 1, $f->getNumberOfRequiredParameters()), count($choices))) as $i => $of) {
        $args[] = $i === $at ? $values[mt_rand(0, count($values) - 1)] : $of[mt_rand(0, count($of) - 1)];
    }
    try {
        $f->invokeArgs($args);
    } catch (Error) {
        return true;
    } catch (Exception) {
    }
    return false;
}

function alwaysRefuses(ReflectionFunction $f, int $at, array $values): bool {
    $choices = [];
    foreach ($f->getParameters() as $p) {
        $of = array_merge(...array_map(fn($t) => samples($t, false), typesOf($p)));
        if ($of === [] || $p->isPassedByReference()) {
            break;
        }
        $choices[] = $of;
    }
    if (count($choices) <= $at || count($choices) < $f->getNumberOfRequiredParameters()) {
        return false;
    }
    mt_srand(1);
    for ($i = 0; $i < CALLS; $i++) {
        if (!refuses($f, $choices, $at, $values)) {
            return false;
        }
    }
    for ($i = 0; $i < CALLS; $i++) {
        if (!refuses($f, $choices, $at, $choices[$at])) {
            return true;
        }
    }
    return false;
}

if (isset($argv[1])) {
    set_time_limit(20);
    [, $name, $at, $values] = $argv;
    ob_start(fn() => '');
    $always = alwaysRefuses(new ReflectionFunction($name), (int) $at, json_decode($values, true));
    ob_end_clean();
    exit($always ? 3 : 0);
}
while (($line = fgets(STDIN)) !== false) {
    [$name, $at, $values] = explode(' ', rtrim($line, "\n"), 3);
    if (!function_exists($name) || !isTried(new ReflectionFunction($name))) {
        continue;
    }
    $asked = proc_open([PHP_BINARY, __FILE__, $name, $at, $values], [['file', '/dev/null', 'r'], ['file', '/dev/null', 'w'], ['file', '/dev/null', 'w']], $pipes);
    if (proc_close($asked) === 3) {
        echo $name, ' ', $at, "\n";
    }
}
