<?php

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Auth;
use Illuminate\Routing\Controller as BaseController;
use Illuminate\Foundation\Validation\ValidatesRequests;
use Illuminate\Foundation\Auth\Access\AuthorizesRequests;

/**
 * Track A base controller (realsee practice, M1-trimmed).
 *
 * Mirrors realsee's response contract: every reply is a JSON object where
 * `message` is merged at the top level together with the payload keys
 * ({code,message,data,meta} style envelopes are left to each controller when
 * needed; the ModelList pipeline parses `data`/`meta` when present).
 *
 * Media helpers from realsee's original are intentionally not ported in M1
 * (medialibrary is a M2 concern, see capability-matrix.md C-list deferrals).
 * Policy capability helpers (getAbilitiesOf / getFrontEndAbilitiesOf) live
 * here, landing together with PolicyBase in M1-4.
 */
abstract class Controller extends BaseController
{
    use AuthorizesRequests, ValidatesRequests;

    /**
     * Current authenticated user (cookie/session auth, realsee practice).
     */
    protected function getCurrentUser(): ?User
    {
        return Auth::check() ? Auth::user() : null;
    }

    /**
     * Ability names the user holds on a resource/model (raw ability keys).
     * Accepts a model instance or a class name (string).
     */
    public function getAbilitiesOf(User $user, $resource, $abilities = null)
    {
        [$klass] = $this->resolvePolicySubject($resource);
        $policy = $this->policyFor($klass);
        if ($policy === null) {
            return [];
        }

        return $policy->abilitiesFilter($user, $resource, $abilities);
    }

    /**
     * Frontend ability names (kebab: ability_model), consumed by buttons /
     * route guards. Accepts a model instance or a class name (string).
     */
    public function getFrontEndAbilitiesOf(User $user, $resource, $abilities = null)
    {
        [$klass] = $this->resolvePolicySubject($resource);
        $policy = $this->policyFor($klass);
        if ($policy === null) {
            return [];
        }

        $allowed = $policy->abilitiesFilter($user, $resource, $abilities);

        return $policy->abilityNamesForFrontEnd($allowed);
    }

    /**
     * Normalize a model instance or class string to [basename, fqcn].
     * Realsee's original concatenated the raw subject into the policy class
     * name, which silently fell back to PolicyBase for FQCN strings; fixed
     * here by always resolving through the class basename.
     */
    protected function resolvePolicySubject($resource): array
    {
        if (is_object($resource)) {
            $fqcn = get_class($resource);
        } elseif (is_string($resource) && class_exists($resource)) {
            $fqcn = $resource;
        } else {
            return [null, null];
        }

        return [class_basename($fqcn), $fqcn];
    }

    protected function policyFor(string $basename)
    {
        $policyKlass = 'App\Policies\\' . $basename . 'Policy';
        if (! class_exists($policyKlass)) {
            $policyKlass = 'App\Policies\PolicyBase';
        }

        return new $policyKlass();
    }

    /**
     * data envelope success: message defaults to empty string.
     */
    protected function responseDataSuccess(array $data): JsonResponse
    {
        return $this->responseSuccess('', $data);
    }

    protected function responseDeleteSuccess($data = [], $code = 200): JsonResponse
    {
        return $this->responseSuccess('record_deleted', $data, $code);
    }

    protected function responseDeleteFail(array $data = [], int $code = 422): JsonResponse
    {
        return $this->responseFail('record_not_deleted', $data, $code);
    }

    protected function responseUpdateSuccess($data = [], $code = 200): JsonResponse
    {
        return $this->responseSuccess('record_updated', $data, $code);
    }

    protected function responseUpdateFail(array $data = [], int $code = 422): JsonResponse
    {
        return $this->responseFail('record_not_updated', $data, $code);
    }

    protected function responseStoreSuccess($data = [], $code = 200): JsonResponse
    {
        return $this->responseSuccess('record_created', $data, $code);
    }

    protected function responseStoreFail(array $data = [], int $code = 422): JsonResponse
    {
        return $this->responseFail('record_not_created', $data, $code);
    }

    protected function responseSuccess(string $message, array $data = [], int $code = 200): JsonResponse
    {
        return $this->response($code, $message, $data);
    }

    protected function responseFail(string $message, array $data = [], int $code = 400): JsonResponse
    {
        return $this->response($code, $message, $data);
    }

    protected function response(int $code, string $message = '', array $data = []): JsonResponse
    {
        return response()->json(array_merge(['message' => $message], $data), $code);
    }
}
