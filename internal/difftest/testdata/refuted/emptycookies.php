<?php

use Symfony\Component\HttpFoundation\Cookie;

$raised = [];
set_error_handler(function (int $level, string $message) use (&$raised): bool {
    $raised[] = $message;

    return true;
});
$deleted = [];
foreach ([null, '', '0', 'a b'] as $value) {
    $deleted[] = str_contains((string) new Cookie('name', $value), 'name=deleted');
}
rawurlencode(null);
restore_error_handler();

return $deleted === [true, true, false, false] && count($raised) === 1;
