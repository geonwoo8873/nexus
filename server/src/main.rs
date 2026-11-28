use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};
// use postgres::{Client, NoTls};

#[get("/api/v1/health")]
async fn hello() -> impl Responder {
    HttpResponse::Ok().body("OK")
}

struct SignInRequest {
    email: String,
    password: String,
}

#[post("/api/v1/signin")]
async fn echo(req_body: web::Json<SignInRequest>) -> impl Responder {
    HttpResponse::Ok().json(&*req_body)
}

async fn manual_hello() -> impl Responder {
    HttpResponse::Ok().body(
        ""
    )
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    HttpServer::new(|| {
        App::new()
            .service(hello)
            .service(echo)
            .route("/api/v1/signin", web::get().to(manual_hello))
    })
    .bind(("127.0.0.1", 20011))?
    .run()
    .await
}