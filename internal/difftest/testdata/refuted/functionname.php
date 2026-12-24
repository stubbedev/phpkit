<?php

$names = [
    \Symfony\Component\Clock\now::class => 'Symfony\Component\Clock\now',
    \Symfony\Component\String\u::class => 'Symfony\Component\String\u',
    \Symfony\Component\String\b::class => 'Symfony\Component\String\b',
    \Symfony\Component\String\s::class => 'Symfony\Component\String\s',
];
foreach ($names as $name => $written) {
    if ($name !== $written || !function_exists($name)) {
        return false;
    }
}

return count($names) === 4;
