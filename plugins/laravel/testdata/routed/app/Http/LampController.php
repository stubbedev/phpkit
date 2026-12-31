<?php

namespace Store\Http;

use Illuminate\Routing\Controller;

class LampController extends Controller
{
    public function __construct()
    {
        $this->middleware('audited', ['only' => ['index', 'show']]);
        $this->middleware(['shop', 'dimmed'])->only('store');
    }
}
