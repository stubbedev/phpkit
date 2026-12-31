<?php

namespace Store;

use Illuminate\Support\Facades\App;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Lang;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\Storage;

class Known
{
    public const HOME = 'home';

    public function routes(string $any): void
    {
        route('home');
        route(self::HOME);
        route('admin.index');
        route('admin.reports.list');
        route('area.inner.one');
        route('area.plain');
        route('second.third');
        route(RouteName::Cart);
        route(Names::ORDER);
        route('photos.comments.index');
        route('comments.show');
        route('people');
        route('users.show');
        route('shop.baskets.index');
        route('profile.update');
        route('avatar.destroy');
        route('cover.edit');
        route('library');
        route('kinds.a.list');
        route('hooks.paid');
        route('status');
        route('shop.basket');
        route('storage.local');
        route('floors.attic');
        route('sign.sunset.open');
        route('wing.east');
        route('quiet');
        route('steps.3');
        route('pages.back');
        route('later.any');
        route('wings.inside');
        app('bell.back');
        app('octane.table');
        app('bell.side');
        config('store.speed');
        config('store.lamps.any');
        route($any);
        if (Route::has('maybe')) {
            route('maybe');
        }
    }

    public function configuration(string $any): void
    {
        config('store.name');
        config('store.tax.rate');
        config('store.hours.monday');
        config('store.hours.sunday');
        config('store.floors.0');
        config('store.runtime.on');
        config('store.absent', 'given');
        config('store.absent') ?? 'given';
        config("store.$any");
        config('unheard.of');
        config('shop.any');
        config('filesystems.cloud');
        Config::set('store.later', true);
        Config::get('store.later');
        if (Config::has('store.maybe')) {
            Config::get('store.maybe');
        }
    }

    public function others(): void
    {
        Route::middleware(['web', 'auth:web', 'throttle:60,1', 'can:refund,order', 'audited', 'shop', 'basket', Http\Middleware\Audit::class]);
        Gate::allows('open-store');
        Gate::allows('refund');
        Gate::allows('shelves.viewAny');
        app('store.till');
        app('till');
        app('store.clock');
        app('shop.basket');
        app('path.base');
        app('env');
        app('filesystem');
        app('ledger');
        app(Names::class);
        App::make('config');
        Auth::guard('web');
        auth('web');
        Storage::disk('bills');
        Storage::disk(Disk::Bills);
        Storage::disk('s3');
        Log::channel('null');
        __('cart.empty');
        __('cart.items.one');
        __('Log in. Now');
        if (Lang::has('cart.maybe')) {
            __('cart.maybe');
        }
    }
}
