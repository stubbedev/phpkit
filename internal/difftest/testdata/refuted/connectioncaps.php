<?php

use GuzzleHttp\Handler\CurlMultiHandler;

$add = new \ReflectionMethod(CurlMultiHandler::class, 'addConnectionCapOptions');
$caps = new \ReflectionClassConstant(CurlMultiHandler::class, 'CONNECTION_CAP_OPTIONS');
$own = get_defined_constants(true)['curl'];
foreach ($caps->getValue() as $constant) {
    if (!str_starts_with($constant, 'CURLMOPT_') || !is_int($own[$constant] ?? 0)) {
        return false;
    }
}

$handler = (new \ReflectionClass(CurlMultiHandler::class))->newInstanceWithoutConstructor();
$options = new \ReflectionProperty(CurlMultiHandler::class, 'options');
$options->setValue($handler, []);
$given = array_filter($caps->getValue(), defined(...));
$add->invoke($handler, array_fill_keys(array_keys($given), 3));

return $add->isPrivate()
    && $caps->isPrivate()
    && $given !== []
    && $options->getValue($handler) === array_fill_keys(array_map(constant(...), array_values($given)), 3);
