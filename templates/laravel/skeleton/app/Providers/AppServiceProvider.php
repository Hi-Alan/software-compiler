<?php

namespace App\Providers;

use App\Auth\LaravelCurrentSubject;
use App\Contracts\CurrentSubject;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        if (interface_exists(CurrentSubject::class)) {
            $this->app->bind(CurrentSubject::class, LaravelCurrentSubject::class);
        }
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        JsonResource::withoutWrapping();
    }
}
