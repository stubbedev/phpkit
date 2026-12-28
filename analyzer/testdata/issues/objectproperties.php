<?php

namespace ObjectProperties;

class Policy
{
    public function trusts(string $name): bool
    {
        return $name !== '';
    }
}

class Holder
{
    /** @var Policy */
    public $policy;

    /** @var Policy|null */
    public $optional;

    public function __construct()
    {
        $this->policy = new Policy();
    }

    public function self(): Holder
    {
        return $this;
    }
}

function negated(Holder $h): void
{
    if (!is_object($h->policy)) {
        echo 1;
    }
}

function chained(Holder $h): void
{
    if (!is_object($h->self()->policy) || $h->self()->policy->trusts('a')) {
        echo 1;
    }
}

function again(Holder $h): void
{
    echo $h->policy->trusts('a');
    if (is_object($h->policy)) {
        echo 1;
    }
    if (!is_object($h->policy)) {
        echo 1;
    }
}

function optional(Holder $h): void
{
    if (!is_object($h->optional) || $h->optional->trusts('a')) {
        echo 1;
    }
}
