<?php

$inspected = \GuzzleHttp\Promise\Utils::inspect(new \GuzzleHttp\Promise\FulfilledPromise(1));

return $inspected === ['state' => \GuzzleHttp\Promise\PromiseInterface::FULFILLED, 'value' => 1];
