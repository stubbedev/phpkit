<?php

$throws = false;
try {
    array_values(@unpack('n', ''));
} catch (TypeError) {
    $throws = true;
}

return $throws && is_array(array_values(unpack('n*', 'abcd')));
