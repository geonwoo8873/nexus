use yew::prelude::*;

#[function_component(Register)]
pub fn register() -> Html {
    let email = use_state(String::new);
    let password = use_state(String::new);

    html! {
        <form>
            <input
                type="text"
                placeholder="Email"
                value={(*email).clone()}
                oninput={move |event: InputEvent| {
                    let input: web_sys::HtmlInputElement =
                        event.target_unchecked_into();
                    email.set(input.value());
                }}
            />
            <input
                type="password"
                placeholder="Password"
                value={(*password).clone()}
                oninput={move |event: InputEvent| {
                    let input: web_sys::HtmlInputElement =
                        event.target_unchecked_into();
                    password.set(input.value());
                }}
            />
            <button type="submit">{ "Register" }</button>
        </form>
    }
}