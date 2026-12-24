<?php

$options = ['json' => 1, 'decode' => 'gzip'];
if (isset($options['json'])) {
    $options['conditional']['type'] = 'a';
}
$kept = false;
if (isset($options['decode']) && is_string($options['decode'])) {
    $options['conditional'] = [];
    $kept = is_string($options['decode']);
}

return $kept;
