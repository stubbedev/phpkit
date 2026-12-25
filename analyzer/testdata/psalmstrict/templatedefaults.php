<?php

namespace PsalmStrict\TemplateDefaults;

/**
 * @template TAsync of bool
 * @template TItem
 */
class Request
{
    /** @var TAsync */
    protected $async = false;

    /** @var list<TItem> */
    protected array $items = [];

    /** @var list<TItem|int> */
    protected array $numbers = [1];

    /** @var TItem|null */
    protected $item = null;

    /** @var bool */
    protected $sent = false;
}
