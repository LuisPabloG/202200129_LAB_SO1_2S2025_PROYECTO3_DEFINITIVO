use actix_web::{web, App, HttpServer, HttpResponse};
use serde::{Deserialize, Serialize};
use std::sync::Arc;
use tokio::sync::Mutex;
use std::collections::VecDeque;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WeatherTweet {
    pub municipality: String,
    pub temperature: i32,
    pub humidity: i32,
    pub weather: String,
}

#[derive(Debug, Clone)]
pub struct AppState {
    pub queue: Arc<Mutex<VecDeque<WeatherTweet>>>,
}

#[actix_web::post("/tweets")]
async fn receive_tweet(
    data: web::Data<AppState>,
    tweet: web::Json<WeatherTweet>,
) -> HttpResponse {
    let tweet_data = tweet.into_inner();
    log::info!("Tweet received: {:?}", tweet_data);
    
    let mut queue = data.queue.lock().await;
    queue.push_back(tweet_data);
    
    HttpResponse::Ok().json(serde_json::json!({
        "status": "received",
        "queue_size": queue.len()
    }))
}

#[actix_web::get("/health")]
async fn health_check() -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({"status": "healthy"}))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    env_logger::init_from_env(env_logger::Env::new().default_filter_or("info"));

    let state = web::Data::new(AppState {
        queue: Arc::new(Mutex::new(VecDeque::new())),
    });

    log::info!("Starting Rust API on 0.0.0.0:8080");

    HttpServer::new(move || {
        App::new()
            .app_data(state.clone())
            .service(receive_tweet)
            .service(health_check)
    })
    .bind("0.0.0.0:8080")?
    .run()
    .await
}
