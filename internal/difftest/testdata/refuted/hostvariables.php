<?php

$routes = new \Symfony\Component\Routing\RouteCollection();
$routes->add('hosted', new \Symfony\Component\Routing\Route('/a/{id}', host: '{sub}.example.com'));
[, , $regexps] = (new \Symfony\Component\Routing\Matcher\Dumper\CompiledUrlMatcherDumper($routes))->getCompiledRoutes();

return str_contains(implode($regexps), '(?=(?i:');
