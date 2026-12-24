<?php

$throws = false;
try {
    constant('CURLOPT_NO_PHP_HAS');
} catch (Error) {
    $throws = true;
}

return $throws && array_all(get_defined_constants(true)['curl'], static fn (mixed $value): bool => is_int($value));
