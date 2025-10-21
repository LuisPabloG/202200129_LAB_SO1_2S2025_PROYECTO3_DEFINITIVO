from locust import HttpUser, task, between
import json
import random

MUNICIPALITIES = ["mixco", "guatemala", "amatitlan", "chinautla"]
WEATHERS = ["sunny", "cloudy", "rainy", "foggy"]

class WeatherTweetUser(HttpUser):
    wait_time = between(0.1, 0.5)

    @task
    def send_tweet(self):
        tweet = {
            "municipality": random.choice(MUNICIPALITIES),
            "temperature": random.randint(15, 35),
            "humidity": random.randint(30, 90),
            "weather": random.choice(WEATHERS)
        }
        
        self.client.post("/tweets", json=tweet)
