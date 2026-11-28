use core::time;

use serde::Serialize;
use wasm_bindgen::JsCast;
use wasm_bindgen_futures::JsFuture;
use web_sys::{Headers, Request, RequestInit, RequestMode, Response};
use yew::prelude::*;

// 사전에 로그인 요청에 대한 데이터 타입을 명시하고 이를 직렬화할 수 있도록 한다.
#[derive(Serialize)]
struct SignInRequest {
    email: String,
    password: String,
    signin_timestamp: i64,
    signin_token: String,
}

// SignIn 컴포넌트는 사용자가 이메일과 비밀번호를 입력하여 로그인 요청을 보낼 수 있는 폼을 렌더링한다.
#[function_component(SignIn)]
pub fn signin() -> Html {
    let email = use_state(String::new);
    let password = use_state(String::new);

    let onsubmit = {
        let email = email.clone();
        let password = password.clone();

        Callback::from(move |event: SubmitEvent| {
            event.prevent_default();

            let email = (*email).clone();
            let password = (*password).clone();

            wasm_bindgen_futures::spawn_local(async move {
                let body = serde_json::to_string(&SignInRequest {
                    email,
                    password,
                    signin_timestamp: time::SystemTime::now().duration_since(time::UNIX_EPOCH).unwrap().as_secs() as i64,
                    signin_token: "".to_string(),
                })
                .unwrap();

                // Request Header를 생성하고 그러지 못한 경우 패닉을 발생시킨다.
                let headers = Headers::new().unwrap();
                // Request Header의 Content-Type을 application/json으로 설정한다.
                headers
                    .set("Content-Type", "application/json")
                    .unwrap();

                // RequestInit 객체를 생성하고 요청 메서드, 모드, 헤더, 바디를 설정한다.
                let options = RequestInit::new();
                options.set_method("POST");
                options.set_mode(RequestMode::Cors);
                options.set_headers(&headers);
                options.set_body(&body.into());

                let request =
                    Request::new_with_str_and_init("/api/v1/signin", &options).unwrap();

                let window = web_sys::window().unwrap();
                let promise = window.fetch_with_request(&request);

                let result = JsFuture::from(promise).await.unwrap();
                let response: Response = result.dyn_into().unwrap();

                if response.ok() {
                    web_sys::console::log_1(&"로그인 성공".into());
                } else {
                    web_sys::console::log_1(&"로그인 실패".into());
                }
            });
        })
    };

    html! {
        <form {onsubmit}>
            <input
                type="text"
                value={(*email).clone()}
                oninput={move |event: InputEvent| {
                    let input: web_sys::HtmlInputElement =
                        event.target_unchecked_into();
                    email.set(input.value());
                }}
            />

            <input
                type="password"
                value={(*password).clone()}
                oninput={move |event: InputEvent| {
                    let input: web_sys::HtmlInputElement =
                        event.target_unchecked_into();
                    password.set(input.value());
                }}
            />
            <button type="submit">{ "Sign In" }</button>
        </form>
    }
}