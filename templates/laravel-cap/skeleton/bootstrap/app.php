<?php

use App\Http\Middleware\SetLocale;
use App\Support\SccTransport;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Middleware\HandleCors;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        api: __DIR__.'/../routes/api.php',
        commands: __DIR__.'/../routes/console.php',
        health: '/up',
        // The API mount point is a target fact, not a framework default:
        // app/Support/SccTransport.php is generated from target.yaml's
        // transport.api_prefix on every build. Naming `api` here instead
        // would be a second truth the compiler cannot see.
        apiPrefix: SccTransport::API_PREFIX,
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->append(HandleCors::class);
        // Accept-Language -> one of the declared locales, else the source
        // language (RFC-0007 §11.8). No-op when the application declares no
        // locales: config/scc_i18n.php is generated only then.
        $middleware->append(SetLocale::class);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        //
    })->create();
