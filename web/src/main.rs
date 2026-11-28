use yew::prelude::*;

use web::components::signin::SignIn;

#[component]
fn App() -> Html {
    let counter = use_state(|| 0);
    let onclick = {
        let counter = counter.clone();
        move |_| {
            let value = *counter + 1;
            counter.set(value);
        }
    };

    // 반드시 최상위 div나 fragment로 감싸야 한다. 
    // [구조: html! {<div> ... </div>} 또는 html! {<> ... </>}]
    html! {
        <>
            <div>
                <SignIn />
                <div>
                    <h1>{ "Counter App" }</h1>
                </div>

                <button {onclick}>{ "+1" }</button>
                <p>{ *counter }</p>
            </div>
        </>
    }
}

fn main() {
    yew::Renderer::<App>::new().render();
}