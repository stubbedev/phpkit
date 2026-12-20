<?php

namespace Assert;

function that($value, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}

function thatAll($values, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}

function thatNullOr($value, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}

function lazy(): LazyAssertion {}
