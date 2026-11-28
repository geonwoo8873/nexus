use yew::prelude::*;

struct SignInUser {
    email: String,
    password: String,
}

#[function_component(SignIn)]
pub fn signin() -> Html {
    let email = use_state(|| "".to_string());
    let password = use_state(|| "".to_string());

    html! {
        <div>
            <h1>{ "Sign In" }</h1>
            <div>
                <form>
                    <div>
                        <label for="email">{ "Email: " }</label>
                        <input type="text" id="email" name="email" value={(*email).clone()} oninput={move |e: InputEvent| {
                            let input: web_sys::HtmlInputElement = e.target_unchecked_into();
                            email.set(input.value());
                        }} />
                    </div>
                    <div>
                        <label for="password">{ "Password: " }</label>
                        <input type="password" id="password" name="password" value={(*password).clone()} oninput={move |e: InputEvent| {
                            let input: web_sys::HtmlInputElement = e.target_unchecked_into();
                            password.set(input.value());
                        }} />
                    </div>
                    <div>
                        <button type="submit">{ "Sign In" }</button>
                    </div>
                </form>
            </div>
        </div>
    }
}